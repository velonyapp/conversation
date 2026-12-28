package mysql

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/velonyapp/conversation/internal/application/common"
	"github.com/velonyapp/conversation/internal/application/query"
	"github.com/velonyapp/conversation/internal/domain/vo"
)

var _ query.ConversationInvite = (*conversationInviteQuery)(nil)

type conversationInviteQuery struct {
	db  *sql.DB
	log *slog.Logger
}

func NewConversationInviteQuery(
	db *sql.DB,
	log *slog.Logger,
) query.ConversationInvite {
	return &conversationInviteQuery{
		db:  db,
		log: log,
	}
}

type queryConversationInviteScanner interface {
	Scan(dest ...any) error
}

type conversationInviteCursor struct {
	ConversationID string    `json:"conversation_id"`
	UserID         string    `json:"user_id"`
	Active         *bool     `json:"active,omitempty"`
	Time           time.Time `json:"time"`
	ID             string    `json:"id"`
}

func (q *conversationInviteQuery) List(ctx context.Context, scope query.ConversationInviteScope, filter query.ConversationInviteFilter, now time.Time, pageSize int32, pageToken string) ([]common.ConversationInviteResult, string, error) {
	var sqlBuilder strings.Builder
	args := []any{
		scope.ConversationID.String(),
		scope.UserID.String(),
		conversationUserRoleOwner,
		conversationUserRoleAdmin,
	}

	sqlBuilder.WriteString(`
		SELECT
			ci.id,
			ci.conversation_id,
			ci.user_id,
			ci.code,
			ci.use_count,
			ci.max_use_count,
			ci.expire_time,
			ci.create_time,
			ci.update_time
		FROM conversation_invites ci
		INNER JOIN conversation_users cu
			ON ci.conversation_id = cu.conversation_id
		WHERE cu.conversation_id = ?
			AND cu.user_id = ?
			AND cu.role IN (?, ?)
	`)

	if filter.Active != nil {
		if *filter.Active {
			sqlBuilder.WriteString(`
				AND (ci.expire_time IS NULL OR ci.expire_time > ?)
				AND (ci.max_use_count IS NULL OR ci.use_count < ci.max_use_count)
			`)
			args = append(args, now)
		} else {
			sqlBuilder.WriteString(`
				AND (
					(ci.expire_time IS NOT NULL AND ci.expire_time <= ?)
					OR (ci.max_use_count IS NOT NULL AND ci.use_count >= ci.max_use_count)
				)
			`)
			args = append(args, now)
		}
	}

	if pageToken != "" {
		data, decodeErr := base64.RawURLEncoding.DecodeString(pageToken)
		if decodeErr != nil {
			return nil, "", common.ErrInvalidPageToken
		}

		var cursor conversationInviteCursor
		if unmarshalErr := json.Unmarshal(data, &cursor); unmarshalErr != nil ||
			cursor.ConversationID != scope.ConversationID.String() ||
			cursor.UserID != scope.UserID.String() ||
			(cursor.Active == nil) != (filter.Active == nil) ||
			(cursor.Active != nil && *cursor.Active != *filter.Active) ||
			cursor.Time.IsZero() ||
			cursor.ID == "" {
			return nil, "", common.ErrInvalidPageToken
		}

		sqlBuilder.WriteString(`
			AND (ci.create_time, ci.id) < (?, ?)
		`)
		args = append(args, cursor.Time, cursor.ID)
	}

	sqlBuilder.WriteString(`
		ORDER BY
			ci.create_time DESC,
			ci.id DESC
		LIMIT ?
	`)
	args = append(args, int64(pageSize)+1)

	rows, err := executor(ctx, q.db).QueryContext(ctx, sqlBuilder.String(), args...)
	if err != nil {
		q.log.ErrorContext(ctx,
			"failed to list conversation invites",
			slog.String("conversation_id", scope.ConversationID.String()),
			slog.String("user_id", scope.UserID.String()),
			slog.Int("page_size", int(pageSize)),
			slog.Any("error", err),
		)
		return nil, "", err
	}
	defer rows.Close()

	invites := make([]common.ConversationInviteResult, 0, pageSize)
	for rows.Next() {
		if len(invites) == int(pageSize) {
			nextCursor := conversationInviteCursor{
				ConversationID: scope.ConversationID.String(),
				UserID:         scope.UserID.String(),
				Active:         filter.Active,
				Time:           invites[len(invites)-1].CreateTime,
				ID:             invites[len(invites)-1].ID,
			}

			data, err := json.Marshal(nextCursor)
			if err != nil {
				q.log.ErrorContext(ctx,
					"failed to marshal conversation invite page token",
					slog.String("conversation_id", scope.ConversationID.String()),
					slog.String("user_id", scope.UserID.String()),
					slog.Any("error", err),
				)
				return nil, "", err
			}

			return invites, base64.RawURLEncoding.EncodeToString(data), nil
		}

		invite, err := scanQueryConversationInvite(rows, now)
		if err != nil {
			q.log.ErrorContext(ctx,
				"failed to scan conversation invite during list",
				slog.Any("error", err),
			)
			return nil, "", err
		}

		invites = append(invites, invite)
	}
	if err := rows.Err(); err != nil {
		q.log.ErrorContext(ctx,
			"failed to iterate conversation invites during list",
			slog.Any("error", err),
		)
		return nil, "", err
	}

	return invites, "", nil
}

func (q *conversationInviteQuery) FindPreview(ctx context.Context, conversationID vo.ConversationID, code vo.ConversationInviteCode) (*query.ConversationInvitePreview, error) {
	const sqlQuery = `
		SELECT
			c.title,
			c.description,
			(SELECT COUNT(*) FROM conversation_users WHERE conversation_id = c.id) AS user_count,
			ci.use_count,
			ci.max_use_count,
			ci.expire_time
		FROM conversation_invites ci
		INNER JOIN conversations c
			ON ci.conversation_id = c.id
		WHERE ci.conversation_id = ?
			AND ci.code = ?
		LIMIT 1
	`

	var (
		title          string
		description    string
		userCount      int32
		useCount       int32
		maxUseCountRaw sql.NullInt32
		expireTimeRaw  sql.NullTime
	)

	row := executor(ctx, q.db).QueryRowContext(ctx, sqlQuery,
		conversationID.String(),
		code.String(),
	)
	if err := row.Scan(
		&title,
		&description,
		&userCount,
		&useCount,
		&maxUseCountRaw,
		&expireTimeRaw,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}

		q.log.ErrorContext(ctx,
			"failed to find conversation preview",
			slog.String("conversation_id", conversationID.String()),
			slog.Any("error", err),
		)
		return nil, err
	}

	var maxUseCount *int32
	if maxUseCountRaw.Valid {
		value := maxUseCountRaw.Int32
		maxUseCount = &value
	}
	var expireTime *time.Time
	if expireTimeRaw.Valid {
		value := expireTimeRaw.Time
		expireTime = &value
	}

	return &query.ConversationInvitePreview{
		Title:       title,
		Description: description,
		UserCount:   userCount,
		UseCount:    useCount,
		MaxUseCount: maxUseCount,
		ExpireTime:  expireTime,
	}, nil
}

func scanQueryConversationInvite(scanner queryConversationInviteScanner, now time.Time) (common.ConversationInviteResult, error) {
	var (
		id             string
		conversationID string
		userIDRaw      sql.NullString
		code           string
		useCount       int32
		maxUseCountRaw sql.NullInt32
		expireTimeRaw  sql.NullTime
		createTime     time.Time
		updateTime     time.Time
	)

	if err := scanner.Scan(
		&id,
		&conversationID,
		&userIDRaw,
		&code,
		&useCount,
		&maxUseCountRaw,
		&expireTimeRaw,
		&createTime,
		&updateTime,
	); err != nil {
		return common.ConversationInviteResult{}, err
	}

	var userID *string
	if userIDRaw.Valid {
		value := userIDRaw.String
		userID = &value
	}
	var maxUseCount *int32
	if maxUseCountRaw.Valid {
		value := maxUseCountRaw.Int32
		maxUseCount = &value
	}
	var expireTime *time.Time
	if expireTimeRaw.Valid {
		value := expireTimeRaw.Time
		expireTime = &value
	}
	active := (expireTime == nil || expireTime.After(now)) && (maxUseCount == nil || useCount < *maxUseCount)

	return common.ConversationInviteResult{
		ID:             id,
		ConversationID: conversationID,
		UserID:         userID,
		Code:           code,
		UseCount:       useCount,
		MaxUseCount:    maxUseCount,
		ExpireTime:     expireTime,
		Active:         active,
		CreateTime:     createTime,
		UpdateTime:     updateTime,
	}, nil
}
