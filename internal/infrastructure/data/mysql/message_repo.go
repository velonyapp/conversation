package mysql

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"time"

	"github.com/velonyapp/conversation/internal/application/domainevent"
	"github.com/velonyapp/conversation/internal/domain/entity"
	"github.com/velonyapp/conversation/internal/domain/repo"
	"github.com/velonyapp/conversation/internal/domain/vo"
)

var _ repo.Message = (*messageRepo)(nil)

type messageRepo struct {
	db         *sql.DB
	dispatcher *domainevent.Dispatcher
	log        *slog.Logger
}

func NewMessageRepo(
	db *sql.DB,
	dispatcher *domainevent.Dispatcher,
	log *slog.Logger,
) repo.Message {
	return &messageRepo{
		db:         db,
		dispatcher: dispatcher,
		log:        log,
	}
}

type repoMessageScanner interface {
	Scan(dest ...any) error
}

func (r *messageRepo) FindByID(ctx context.Context, messageID vo.MessageID) (*entity.Message, error) {
	const query = `
		SELECT
			id,
			conversation_id,
			author_type,
			user_id,
			agent_id,
			content,
			create_time,
			update_time,
			version
		FROM messages
		WHERE id = ?
		LIMIT 1
	`

	row := executor(ctx, r.db).QueryRowContext(ctx, query, messageID.String())

	message, err := scanRepoMessage(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}

		r.log.ErrorContext(ctx,
			"failed to find message",
			slog.String("message_id", messageID.String()),
			slog.Any("error", err),
		)
		return nil, err
	}

	return message, nil
}

func (r *messageRepo) Save(ctx context.Context, message *entity.Message) error {
	if !message.IsDirty() {
		return nil
	}

	if message.IsDeleted() {
		if !message.IsNew() {
			const query = `
        	    DELETE FROM messages
        	    WHERE id = ?
        	`

			if _, err := executor(ctx, r.db).ExecContext(ctx, query,
				message.ID().String(),
			); err != nil {
				r.log.ErrorContext(ctx,
					"failed to delete message",
					slog.String("message_id", message.ID().String()),
					slog.Any("error", err),
				)
				return err
			}
		}
	} else {
		var userID any
		if message.HasUser() {
			userID = message.UserID().String()
		}
		var agentID any
		if message.HasAgent() {
			agentID = message.AgentID().String()
		}

		if message.IsNew() {
			const query = `
				INSERT INTO messages (
					id,
					conversation_id,
					author_type,
					user_id,
					agent_id,
					content,
					create_time,
					update_time,
					version
				)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
			`

			if _, err := executor(ctx, r.db).ExecContext(ctx, query,
				message.ID().String(),
				message.ConversationID().String(),
				formatMessageAuthorType(message.AuthorType().String()),
				userID,
				agentID,
				message.Content().String(),
				message.CreateTime(),
				message.UpdateTime(),
				message.Version(),
			); err != nil {
				r.log.ErrorContext(ctx,
					"failed to insert message",
					slog.String("message_id", message.ID().String()),
					slog.String("conversation_id", message.ConversationID().String()),
					slog.Any("error", err),
				)
				return err
			}
		} else {
			const query = `
			    UPDATE messages
			    SET
			        content = ?,
			        update_time = ?,
			        version = ?
			    WHERE id = ?
			        AND version = ?
			`

			result, err := executor(ctx, r.db).ExecContext(ctx, query,
				message.Content().String(),
				message.UpdateTime(),
				message.Version(),
				message.ID().String(),
				message.Version()-1,
			)
			if err != nil {
				r.log.ErrorContext(ctx,
					"failed to update message",
					slog.String("message_id", message.ID().String()),
					slog.Any("error", err),
				)
				return err
			}
			rowsAffected, err := result.RowsAffected()
			if err != nil {
				r.log.ErrorContext(ctx,
					"failed to get message rows affected",
					slog.String("message_id", message.ID().String()),
					slog.Any("error", err),
				)
				return err
			}
			if rowsAffected == 0 {
				return repo.ErrMessageVersionConflict
			}
		}
	}

	for _, domainEvent := range message.PullEvents() {
		if err := r.dispatcher.Dispatch(ctx, domainEvent); err != nil {
			r.log.ErrorContext(ctx,
				"failed to dispatch message domain event",
				slog.String("message_id", message.ID().String()),
				slog.Any("error", err),
			)
			return err
		}
	}

	message.MarkPersisted()

	return nil
}

func scanRepoMessage(scanner repoMessageScanner) (*entity.Message, error) {
	var (
		idRaw             string
		conversationIDRaw string
		authorTypeRaw     uint8
		userIDRaw         sql.NullString
		agentIDRaw        sql.NullString
		contentRaw        string
		createTime        time.Time
		updateTime        time.Time
		version           uint32
	)

	if err := scanner.Scan(
		&idRaw,
		&conversationIDRaw,
		&authorTypeRaw,
		&userIDRaw,
		&agentIDRaw,
		&contentRaw,
		&createTime,
		&updateTime,
		&version,
	); err != nil {
		return nil, err
	}

	id, _ := vo.NewMessageID(idRaw)
	conversationID, _ := vo.NewConversationID(conversationIDRaw)
	authorType, _ := vo.NewMessageAuthorType(parseMessageAuthorType(authorTypeRaw))
	var userID *vo.UserID
	if userIDRaw.Valid {
		value := vo.NewUserID(userIDRaw.String)
		userID = &value
	}
	var agentID *vo.AgentID
	if agentIDRaw.Valid {
		value := vo.NewAgentID(agentIDRaw.String)
		agentID = &value
	}
	content, _ := vo.NewMessageContent(contentRaw)

	return entity.ReconstituteMessage(
		id,
		conversationID,
		authorType,
		userID,
		agentID,
		content,
		createTime,
		updateTime,
		nil,
		version,
	), nil
}