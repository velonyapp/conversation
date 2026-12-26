package mysql

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/velonyapp/conversation/internal/domain/entity"
	"github.com/velonyapp/conversation/internal/domain/repo"
	"github.com/velonyapp/conversation/internal/domain/vo"
)

var _ repo.ConversationInvite = (*conversationInviteRepo)(nil)

type conversationInviteRepo struct {
	db  *sql.DB
	log *slog.Logger
}

func NewConversationInviteRepo(
	db *sql.DB,
	log *slog.Logger,
) repo.ConversationInvite {
	return &conversationInviteRepo{
		db:  db,
		log: log,
	}
}

type repoConversationInviteScanner interface {
	Scan(dest ...any) error
}

func (r *conversationInviteRepo) FindByID(ctx context.Context, conversationInviteID vo.ConversationInviteID) (*entity.ConversationInvite, error) {
	const query = `
		SELECT
			id,
			conversation_id,
			user_id,
			code,
			use_count,
			max_use_count,
			expire_time,
			create_time,
			update_time,
			version
		FROM conversation_invites
		WHERE id = ?
		LIMIT 1
	`

	row := executor(ctx, r.db).QueryRowContext(ctx, query, conversationInviteID.String())

	invite, err := scanRepoConversationInvite(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}

		r.log.ErrorContext(ctx,
			"failed to find conversation invite",
			slog.String("conversation_invite_id", conversationInviteID.String()),
			slog.Any("error", err),
		)
		return nil, err
	}

	return invite, nil
}

func (r *conversationInviteRepo) FindByConversationIDAndCode(ctx context.Context, conversationID vo.ConversationID, code vo.ConversationInviteCode) (*entity.ConversationInvite, error) {
	const query = `
		SELECT
			id,
			conversation_id,
			user_id,
			code,
			use_count,
			max_use_count,
			expire_time,
			create_time,
			update_time,
			version
		FROM conversation_invites
		WHERE conversation_id = ?
			AND code = ?
		LIMIT 1
	`

	row := executor(ctx, r.db).QueryRowContext(ctx, query,
		conversationID.String(),
		code.String(),
	)

	invite, err := scanRepoConversationInvite(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}

		r.log.ErrorContext(ctx,
			"failed to find conversation invite by conversation ID and code",
			slog.String("conversation_id", conversationID.String()),
			slog.Any("error", err),
		)
		return nil, err
	}

	return invite, nil
}

func (r *conversationInviteRepo) Save(ctx context.Context, invite *entity.ConversationInvite) error {
	if !invite.IsDirty() {
		return nil
	}

	if invite.IsDeleted() {
		if !invite.IsNew() {
			const query = `
				DELETE FROM conversation_invites
				WHERE id = ?
			`

			if _, err := executor(ctx, r.db).ExecContext(ctx, query, invite.ID().String()); err != nil {
				r.log.ErrorContext(ctx,
					"failed to delete conversation invite",
					slog.String("conversation_invite_id", invite.ID().String()),
					slog.Any("error", err),
				)
				return err
			}
		}
	} else {
		if invite.IsNew() {
			var userID any
			if invite.HasUser() {
				userID = invite.UserID().String()
			}

			var maxUseCount any
			if invite.HasMaxUseCount() {
				maxUseCount = *invite.MaxUseCount()
			}

			var expireTime any
			if invite.HasExpireTime() {
				expireTime = *invite.ExpireTime()
			}

			const query = `
				INSERT INTO conversation_invites (
					id,
					conversation_id,
					user_id,
					code,
					use_count,
					max_use_count,
					expire_time,
					create_time,
					update_time,
					version
				)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			`

			if _, err := executor(ctx, r.db).ExecContext(ctx, query,
				invite.ID().String(),
				invite.ConversationID().String(),
				userID,
				invite.Code().String(),
				invite.UseCount(),
				maxUseCount,
				expireTime,
				invite.CreateTime(),
				invite.UpdateTime(),
				invite.Version(),
			); err != nil {
				var mysqlErr *mysql.MySQLError
				if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
					return repo.ErrConversationInviteCodeConflict
				}

				r.log.ErrorContext(ctx,
					"failed to insert conversation invite",
					slog.String("conversation_invite_id", invite.ID().String()),
					slog.String("conversation_id", invite.ConversationID().String()),
					slog.Any("error", err),
				)
				return err
			}
		} else {
			const query = `
				UPDATE conversation_invites
				SET
					use_count = ?,
					update_time = ?,
					version = ?
				WHERE id = ?
					AND version = ?
			`

			result, err := executor(ctx, r.db).ExecContext(ctx, query,
				invite.UseCount(),
				invite.UpdateTime(),
				invite.Version(),
				invite.ID().String(),
				invite.Version()-1,
			)
			if err != nil {
				r.log.ErrorContext(ctx,
					"failed to update conversation invite",
					slog.String("conversation_invite_id", invite.ID().String()),
					slog.Any("error", err),
				)
				return err
			}
			rowsAffected, err := result.RowsAffected()
			if err != nil {
				r.log.ErrorContext(ctx,
					"failed to get conversation invite rows affected",
					slog.String("conversation_invite_id", invite.ID().String()),
					slog.Any("error", err),
				)
				return err
			}
			if rowsAffected == 0 {
				return repo.ErrConversationInviteVersionConflict
			}
		}
	}

	invite.MarkPersisted()

	return nil
}

func scanRepoConversationInvite(scanner repoConversationInviteScanner) (*entity.ConversationInvite, error) {
	var (
		idRaw             string
		conversationIDRaw string
		userIDRaw         sql.NullString
		codeRaw           string
		useCount          int32
		maxUseCountRaw    sql.NullInt32
		expireTimeRaw     sql.NullTime
		createTime        time.Time
		updateTime        time.Time
		version           uint32
	)

	if err := scanner.Scan(
		&idRaw,
		&conversationIDRaw,
		&userIDRaw,
		&codeRaw,
		&useCount,
		&maxUseCountRaw,
		&expireTimeRaw,
		&createTime,
		&updateTime,
		&version,
	); err != nil {
		return nil, err
	}

	id, _ := vo.NewConversationInviteID(idRaw)
	conversationID, _ := vo.NewConversationID(conversationIDRaw)
	var userID *vo.UserID
	if userIDRaw.Valid {
		value := vo.NewUserID(userIDRaw.String)
		userID = &value
	}
	code, _ := vo.NewConversationInviteCode(codeRaw)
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

	return entity.ReconstituteConversationInvite(
		id,
		conversationID,
		userID,
		code,
		useCount,
		maxUseCount,
		expireTime,
		createTime,
		updateTime,
		nil,
		version,
	), nil
}
