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

var _ query.ConversationUser = (*conversationUserQuery)(nil)

type conversationUserQuery struct {
	db  *sql.DB
	log *slog.Logger
}

func NewConversationUserQuery(
	db *sql.DB,
	log *slog.Logger,
) query.ConversationUser {
	return &conversationUserQuery{
		db:  db,
		log: log,
	}
}

type queryConversationUserScanner interface {
	Scan(dest ...any) error
}

func (q *conversationUserQuery) Find(ctx context.Context, conversationUserID vo.ConversationUserID, scope query.ConversationUserScope) (*common.ConversationUserResult, error) {
	const query = `
		SELECT
		    cu.id,
		    cu.user_id,
		    cu.role,
		    cu.create_time,
		    cu.update_time
		FROM conversation_users cu
		JOIN conversation_users me
		    ON me.conversation_id = cu.conversation_id
		WHERE cu.id = ?
		    AND me.conversation_id = ?
		    AND me.user_id = ?
		LIMIT 1
	`

	row := executor(ctx, q.db).QueryRowContext(ctx, query,
		conversationUserID.String(),
		scope.ConversationID.String(),
		scope.UserID.String(),
	)

	conversationUser, err := scanQueryConversationUser(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}

		q.log.ErrorContext(ctx,
			"failed to find conversation user",
			slog.String("conversation_user_id", conversationUserID.String()),
			slog.String("conversation_id", scope.ConversationID.String()),
			slog.String("user_id", scope.UserID.String()),
			slog.Any("error", err),
		)
		return nil, err
	}

	return &conversationUser, nil
}

func (q *conversationUserQuery) FindMe(ctx context.Context, scope query.ConversationUserScope) (*common.ConversationUserResult, error) {
	const query = `
		SELECT
			cu.id,
			cu.user_id,
			cu.role,
			cu.create_time,
			cu.update_time
		FROM conversation_users cu
		WHERE cu.conversation_id = ?
			AND cu.user_id = ?
		LIMIT 1
	`

	row := executor(ctx, q.db).QueryRowContext(ctx, query,
		scope.ConversationID.String(),
		scope.UserID.String(),
	)

	conversationUser, err := scanQueryConversationUser(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}

		q.log.ErrorContext(ctx,
			"failed to find own conversation user",
			slog.String("conversation_id", scope.ConversationID.String()),
			slog.String("user_id", scope.UserID.String()),
			slog.Any("error", err),
		)
		return nil, err
	}

	return &conversationUser, nil
}

func (q *conversationUserQuery) BatchFind(ctx context.Context, conversationUserIDs []vo.ConversationUserID, scope query.ConversationUserScope) (map[vo.ConversationUserID]common.ConversationUserResult, error) {
	results := make(map[vo.ConversationUserID]common.ConversationUserResult, len(conversationUserIDs))
	if len(conversationUserIDs) == 0 {
		return results, nil
	}

	placeholders := make([]string, len(conversationUserIDs))
	args := make([]any, len(conversationUserIDs))

	for i, conversationUserID := range conversationUserIDs {
		placeholders[i] = "?"
		args[i] = conversationUserID.String()
	}

	args = append(args, scope.ConversationID.String())
	args = append(args, scope.UserID.String())

	query := `
	    SELECT
	        cu.id,
	        cu.user_id,
	        cu.role,
	        cu.create_time,
	        cu.update_time
	    FROM conversation_users cu
	    JOIN conversation_users me
	        ON me.conversation_id = cu.conversation_id
	    WHERE cu.id IN (` + strings.Join(placeholders, ", ") + `)
	        AND me.conversation_id = ?
	        AND me.user_id = ?
	`

	rows, err := executor(ctx, q.db).QueryContext(ctx, query, args...)
	if err != nil {
		q.log.ErrorContext(ctx,
			"failed to batch find conversation users",
			slog.Int("conversation_user_count", len(conversationUserIDs)),
			slog.String("conversation_id", scope.ConversationID.String()),
			slog.String("user_id", scope.UserID.String()),
			slog.Any("error", err),
		)
		return nil, err
	}
	defer rows.Close()

	conversationUsers := make(map[string]common.ConversationUserResult, len(conversationUserIDs))
	for rows.Next() {
		conversationUser, err := scanQueryConversationUser(rows)
		if err != nil {
			q.log.ErrorContext(ctx,
				"failed to scan conversation user during batch find",
				slog.Any("error", err),
			)
			return nil, err
		}

		conversationUsers[conversationUser.ID] = conversationUser
	}

	if err := rows.Err(); err != nil {
		q.log.ErrorContext(ctx,
			"failed to iterate conversation users during batch find",
			slog.Any("error", err),
		)
		return nil, err
	}

	for _, conversationUserID := range conversationUserIDs {
		if conversationUser, ok := conversationUsers[conversationUserID.String()]; ok {
			results[conversationUserID] = conversationUser
		}
	}

	return results, nil
}

func (q *conversationUserQuery) BatchFindByUser(ctx context.Context, userIDs []vo.UserID, scope query.ConversationUserScope) (map[vo.UserID]common.ConversationUserResult, error) {
	results := make(map[vo.UserID]common.ConversationUserResult, len(userIDs))
	if len(userIDs) == 0 {
		return results, nil
	}

	placeholders := make([]string, len(userIDs))
	args := make([]any, len(userIDs))

	for i, userID := range userIDs {
		placeholders[i] = "?"
		args[i] = userID.String()
	}

	args = append(args, scope.ConversationID.String())
	args = append(args, scope.UserID.String())

	query := `
	    SELECT
	        cu.id,
	        cu.user_id,
	        cu.role,
	        cu.create_time,
	        cu.update_time
	    FROM conversation_users cu
	    JOIN conversation_users me
	        ON me.conversation_id = cu.conversation_id
	    WHERE cu.user_id IN (` + strings.Join(placeholders, ", ") + `)
	        AND me.conversation_id = ?
	        AND me.user_id = ?
	`

	rows, err := executor(ctx, q.db).QueryContext(ctx, query, args...)
	if err != nil {
		q.log.ErrorContext(ctx,
			"failed to batch find conversation users by user",
			slog.Int("user_count", len(userIDs)),
			slog.String("conversation_id", scope.ConversationID.String()),
			slog.String("user_id", scope.UserID.String()),
			slog.Any("error", err),
		)
		return nil, err
	}
	defer rows.Close()

	conversationUsers := make(map[string]common.ConversationUserResult, len(userIDs))
	for rows.Next() {
		conversationUser, err := scanQueryConversationUser(rows)
		if err != nil {
			q.log.ErrorContext(ctx,
				"failed to scan conversation user during batch find by user",
				slog.Any("error", err),
			)
			return nil, err
		}

		conversationUsers[conversationUser.UserID] = conversationUser
	}

	if err := rows.Err(); err != nil {
		q.log.ErrorContext(ctx,
			"failed to iterate conversation users during batch find by user",
			slog.Any("error", err),
		)
		return nil, err
	}

	for _, userID := range userIDs {
		if conversationUser, ok := conversationUsers[userID.String()]; ok {
			results[userID] = conversationUser
		}
	}

	return results, nil
}

type conversationUserCursor struct {
	ConversationID string    `json:"conversation_id"`
	UserID         string    `json:"user_id"`
	Role           uint8     `json:"role"`
	Time           time.Time `json:"time"`
	ID             string    `json:"id"`
}

func (q *conversationUserQuery) List(ctx context.Context, scope query.ConversationUserScope, pageSize int32, pageToken string) ([]common.ConversationUserResult, string, error) {
	var (
		rows *sql.Rows
		err  error
	)
	if pageToken == "" {
		const query = `
		    SELECT
		        cu.id,
		        cu.user_id,
		        cu.role,
		        cu.create_time,
		        cu.update_time
		    FROM conversation_users cu
		    JOIN conversation_users me
		        ON me.conversation_id = cu.conversation_id
		    WHERE me.conversation_id = ?
		        AND me.user_id = ?
		    ORDER BY
		        cu.role ASC,
		        cu.update_time ASC,
		        cu.id ASC
		    LIMIT ?
		`

		rows, err = executor(ctx, q.db).QueryContext(ctx, query,
			scope.ConversationID.String(),
			scope.UserID.String(),
			int64(pageSize)+1,
		)
	} else {
		data, decodeErr := base64.RawURLEncoding.DecodeString(pageToken)
		if decodeErr != nil {
			return nil, "", common.ErrInvalidPageToken
		}

		var cursor conversationUserCursor
		if unmarshalErr := json.Unmarshal(data, &cursor); unmarshalErr != nil ||
			cursor.ConversationID != scope.ConversationID.String() ||
			cursor.UserID != scope.UserID.String() ||
			cursor.Time.IsZero() ||
			cursor.ID == "" {
			return nil, "", common.ErrInvalidPageToken
		}

		const query = `
		    SELECT
		        cu.id,
		        cu.user_id,
		        cu.role,
		        cu.create_time,
		        cu.update_time
		    FROM conversation_users cu
		    JOIN conversation_users me
		        ON me.conversation_id = cu.conversation_id
		    WHERE me.conversation_id = ?
		        AND me.user_id = ?
		        AND (cu.role, cu.update_time, cu.id) > (?, ?, ?)
		    ORDER BY
		        cu.role ASC,
		        cu.update_time ASC,
		        cu.id ASC
		    LIMIT ?
		`

		rows, err = executor(ctx, q.db).QueryContext(ctx, query,
			scope.ConversationID.String(),
			scope.UserID.String(),
			cursor.Role,
			cursor.Time,
			cursor.ID,
			int64(pageSize)+1,
		)
	}
	if err != nil {
		q.log.ErrorContext(ctx,
			"failed to list conversation users",
			slog.String("conversation_id", scope.ConversationID.String()),
			slog.String("user_id", scope.UserID.String()),
			slog.Int("page_size", int(pageSize)),
			slog.Any("error", err),
		)
		return nil, "", err
	}
	defer rows.Close()

	conversationUsers := make([]common.ConversationUserResult, 0, pageSize)
	for rows.Next() {
		if len(conversationUsers) == int(pageSize) {
			nextCursor := conversationUserCursor{
				ConversationID: scope.ConversationID.String(),
				UserID:         scope.UserID.String(),
				Role:           formatConversationUserRole(conversationUsers[len(conversationUsers)-1].Role),
				Time:           conversationUsers[len(conversationUsers)-1].UpdateTime,
				ID:             conversationUsers[len(conversationUsers)-1].ID,
			}

			data, err := json.Marshal(nextCursor)
			if err != nil {
				q.log.ErrorContext(ctx,
					"failed to marshal conversation user page token",
					slog.String("conversation_id", scope.ConversationID.String()),
					slog.String("user_id", scope.UserID.String()),
					slog.Any("error", err),
				)
				return nil, "", err
			}

			return conversationUsers, base64.RawURLEncoding.EncodeToString(data), nil
		}

		conversationUser, err := scanQueryConversationUser(rows)
		if err != nil {
			q.log.ErrorContext(ctx,
				"failed to scan conversation user during list",
				slog.Any("error", err),
			)
			return nil, "", err
		}

		conversationUsers = append(conversationUsers, conversationUser)
	}
	if err := rows.Err(); err != nil {
		q.log.ErrorContext(ctx,
			"failed to iterate conversation users during list",
			slog.Any("error", err),
		)
		return nil, "", err
	}

	return conversationUsers, "", nil
}

func scanQueryConversationUser(scanner queryConversationUserScanner) (common.ConversationUserResult, error) {
	var (
		id         string
		userID     string
		role       uint8
		createTime time.Time
		updateTime time.Time
	)

	if err := scanner.Scan(
		&id,
		&userID,
		&role,
		&createTime,
		&updateTime,
	); err != nil {
		return common.ConversationUserResult{}, err
	}

	return common.ConversationUserResult{
		ID:         id,
		UserID:     userID,
		Role:       parseConversationUserRole(role),
		CreateTime: createTime,
		UpdateTime: updateTime,
	}, nil
}