package mysql

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/velonyapp/conversation/internal/application/domainevent"
	"github.com/velonyapp/conversation/internal/domain/entity"
	"github.com/velonyapp/conversation/internal/domain/repo"
	"github.com/velonyapp/conversation/internal/domain/vo"
)

var _ repo.ConversationAgent = (*conversationAgentRepo)(nil)

type conversationAgentRepo struct {
	db         *sql.DB
	dispatcher *domainevent.Dispatcher
	log        *slog.Logger
}

func NewConversationAgentRepo(
	db *sql.DB,
	dispatcher *domainevent.Dispatcher,
	log *slog.Logger,
) repo.ConversationAgent {
	return &conversationAgentRepo{
		db:         db,
		dispatcher: dispatcher,
		log:        log,
	}
}

type repoConversationAgentScanner interface {
	Scan(dest ...any) error
}

func (r *conversationAgentRepo) FindByID(ctx context.Context, conversationAgentID vo.ConversationAgentID) (*entity.ConversationAgent, error) {
	const query = `
		SELECT
			id,
			conversation_id,
			agent_id,
			create_time
		FROM conversation_agents
		WHERE id = ?
		LIMIT 1
	`

	row := executor(ctx, r.db).QueryRowContext(ctx, query, conversationAgentID.String())

	conversationAgent, err := scanRepoConversationAgent(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}

		r.log.ErrorContext(ctx,
			"failed to find conversation agent",
			slog.String("conversation_agent_id", conversationAgentID.String()),
			slog.Any("error", err),
		)
		return nil, err
	}

	return conversationAgent, nil
}

func (r *conversationAgentRepo) FindByConversationIDAndAgentID(ctx context.Context, conversationID vo.ConversationID, agentID vo.AgentID) (*entity.ConversationAgent, error) {
	const query = `
		SELECT
			id,
			conversation_id,
			agent_id,
			create_time
		FROM conversation_agents
		WHERE conversation_id = ? AND agent_id = ?
		LIMIT 1
	`

	row := executor(ctx, r.db).QueryRowContext(ctx, query, conversationID.String(), agentID.String())

	conversationAgent, err := scanRepoConversationAgent(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}

		r.log.ErrorContext(ctx,
			"failed to find conversation agent by conversation ID and agent ID",
			slog.String("conversation_id", conversationID.String()),
			slog.String("agent_id", agentID.String()),
			slog.Any("error", err),
		)
		return nil, err
	}

	return conversationAgent, nil
}

func (r *conversationAgentRepo) Save(ctx context.Context, conversationAgent *entity.ConversationAgent) error {
	if !conversationAgent.IsDirty() {
		return nil
	}

	if conversationAgent.IsRemoved() {
		if !conversationAgent.IsNew() {
			const query = `
				DELETE FROM conversation_agents
				WHERE id = ?
			`

			_, err := executor(ctx, r.db).ExecContext(ctx, query, conversationAgent.ID().String())
			if err != nil {
				r.log.ErrorContext(ctx,
					"failed to delete conversation agent",
					slog.String("conversation_agent_id", conversationAgent.ID().String()),
					slog.Any("error", err),
				)
				return err
			}
		}
	} else if conversationAgent.IsNew() {
		const query = `
			INSERT INTO conversation_agents (
				id,
				conversation_id,
				agent_id,
				create_time
			)
			VALUES (?, ?, ?, ?)
		`

		if _, err := executor(ctx, r.db).ExecContext(ctx, query,
			conversationAgent.ID().String(),
			conversationAgent.ConversationID().String(),
			conversationAgent.AgentID().String(),
			conversationAgent.CreateTime(),
		); err != nil {
			var mysqlErr *mysql.MySQLError
			if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
				return repo.ErrConversationAgentAlreadyExists
			}

			r.log.ErrorContext(ctx,
				"failed to insert conversation agent",
				slog.String("conversation_agent_id", conversationAgent.ID().String()),
				slog.Any("error", err),
			)
			return err
		}
	}

	for _, domainEvent := range conversationAgent.PullEvents() {
		if err := r.dispatcher.Dispatch(ctx, domainEvent); err != nil {
			r.log.ErrorContext(ctx,
				"failed to dispatch conversation agent domain event",
				slog.String("conversation_agent_id", conversationAgent.ID().String()),
				slog.Any("error", err),
			)
			return err
		}
	}

	conversationAgent.MarkPersisted()

	return nil
}

func scanRepoConversationAgent(scanner repoConversationAgentScanner) (*entity.ConversationAgent, error) {
	var (
		idRaw             string
		conversationIDRaw string
		agentIDRaw        string
		createTime        time.Time
	)

	if err := scanner.Scan(
		&idRaw,
		&conversationIDRaw,
		&agentIDRaw,
		&createTime,
	); err != nil {
		return nil, err
	}

	id, _ := vo.NewConversationAgentID(idRaw)
	conversationID, _ := vo.NewConversationID(conversationIDRaw)
	agentID := vo.NewAgentID(agentIDRaw)

	return entity.ReconstituteConversationAgent(
		id,
		conversationID,
		agentID,
		createTime,
		nil,
	), nil
}
