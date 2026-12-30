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

var _ query.ConversationAgent = (*conversationAgentQuery)(nil)

type conversationAgentQuery struct {
	db  *sql.DB
	log *slog.Logger
}

func NewConversationAgentQuery(
	db *sql.DB,
	log *slog.Logger,
) query.ConversationAgent {
	return &conversationAgentQuery{
		db:  db,
		log: log,
	}
}

type queryConversationAgentScanner interface {
	Scan(dest ...any) error
}

func (q *conversationAgentQuery) Find(ctx context.Context, conversationAgentID vo.ConversationAgentID, scope query.ConversationAgentScope) (*common.ConversationAgentResult, error) {
	const query = `
		SELECT
		    ca.id,
		    ca.agent_id,
		    ca.create_time
		FROM conversation_agents ca
		JOIN conversation_users me
		    ON me.conversation_id = ca.conversation_id
		WHERE ca.id = ?
		    AND me.conversation_id = ?
		    AND me.user_id = ?
		LIMIT 1
	`

	row := executor(ctx, q.db).QueryRowContext(ctx, query,
		conversationAgentID.String(),
		scope.ConversationID.String(),
		scope.UserID.String(),
	)

	conversationAgent, err := scanQueryConversationAgent(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}

		q.log.ErrorContext(ctx,
			"failed to find conversation agent",
			slog.String("conversation_agent_id", conversationAgentID.String()),
			slog.String("conversation_id", scope.ConversationID.String()),
			slog.String("user_id", scope.UserID.String()),
			slog.Any("error", err),
		)
		return nil, err
	}

	return &conversationAgent, nil
}

func (q *conversationAgentQuery) BatchFind(ctx context.Context, conversationAgentIDs []vo.ConversationAgentID, scope query.ConversationAgentScope) (map[vo.ConversationAgentID]common.ConversationAgentResult, error) {
	results := make(map[vo.ConversationAgentID]common.ConversationAgentResult, len(conversationAgentIDs))
	if len(conversationAgentIDs) == 0 {
		return results, nil
	}

	placeholders := make([]string, len(conversationAgentIDs))
	args := make([]any, len(conversationAgentIDs))

	for i, conversationAgentID := range conversationAgentIDs {
		placeholders[i] = "?"
		args[i] = conversationAgentID.String()
	}

	args = append(args, scope.ConversationID.String())
	args = append(args, scope.UserID.String())

	query := `
	    SELECT
	        ca.id,
	        ca.agent_id,
	        ca.create_time
	    FROM conversation_agents ca
	    JOIN conversation_users me
	        ON me.conversation_id = ca.conversation_id
	    WHERE ca.id IN (` + strings.Join(placeholders, ", ") + `)
	        AND me.conversation_id = ?
	        AND me.user_id = ?
	`

	rows, err := executor(ctx, q.db).QueryContext(ctx, query, args...)
	if err != nil {
		q.log.ErrorContext(ctx,
			"failed to batch find conversation agents",
			slog.Int("conversation_agent_count", len(conversationAgentIDs)),
			slog.String("conversation_id", scope.ConversationID.String()),
			slog.String("user_id", scope.UserID.String()),
			slog.Any("error", err),
		)
		return nil, err
	}
	defer rows.Close()

	conversationAgents := make(map[string]common.ConversationAgentResult, len(conversationAgentIDs))
	for rows.Next() {
		conversationAgent, err := scanQueryConversationAgent(rows)
		if err != nil {
			q.log.ErrorContext(ctx,
				"failed to scan conversation agent during batch find",
				slog.Any("error", err),
			)
			return nil, err
		}

		conversationAgents[conversationAgent.ID] = conversationAgent
	}

	if err := rows.Err(); err != nil {
		q.log.ErrorContext(ctx,
			"failed to iterate conversation agents during batch find",
			slog.Any("error", err),
		)
		return nil, err
	}

	for _, conversationAgentID := range conversationAgentIDs {
		if conversationAgent, ok := conversationAgents[conversationAgentID.String()]; ok {
			results[conversationAgentID] = conversationAgent
		}
	}

	return results, nil
}

func (q *conversationAgentQuery) BatchFindByAgent(ctx context.Context, agentIDs []vo.AgentID, scope query.ConversationAgentScope) (map[vo.AgentID]common.ConversationAgentResult, error) {
	results := make(map[vo.AgentID]common.ConversationAgentResult, len(agentIDs))
	if len(agentIDs) == 0 {
		return results, nil
	}

	placeholders := make([]string, len(agentIDs))
	args := make([]any, len(agentIDs))

	for i, agentID := range agentIDs {
		placeholders[i] = "?"
		args[i] = agentID.String()
	}

	args = append(args, scope.ConversationID.String())
	args = append(args, scope.UserID.String())

	query := `
	    SELECT
	        ca.id,
	        ca.agent_id,
	        ca.create_time
	    FROM conversation_agents ca
	    JOIN conversation_users me
	        ON me.conversation_id = ca.conversation_id
	    WHERE ca.agent_id IN (` + strings.Join(placeholders, ", ") + `)
	        AND me.conversation_id = ?
	        AND me.user_id = ?
	`

	rows, err := executor(ctx, q.db).QueryContext(ctx, query, args...)
	if err != nil {
		q.log.ErrorContext(ctx,
			"failed to batch find conversation agents by agent",
			slog.Int("agent_count", len(agentIDs)),
			slog.String("conversation_id", scope.ConversationID.String()),
			slog.String("user_id", scope.UserID.String()),
			slog.Any("error", err),
		)
		return nil, err
	}
	defer rows.Close()

	conversationAgents := make(map[string]common.ConversationAgentResult, len(agentIDs))
	for rows.Next() {
		conversationAgent, err := scanQueryConversationAgent(rows)
		if err != nil {
			q.log.ErrorContext(ctx,
				"failed to scan conversation agent during batch find by agent",
				slog.Any("error", err),
			)
			return nil, err
		}

		conversationAgents[conversationAgent.AgentID] = conversationAgent
	}

	if err := rows.Err(); err != nil {
		q.log.ErrorContext(ctx,
			"failed to iterate conversation agents during batch find by agent",
			slog.Any("error", err),
		)
		return nil, err
	}

	for _, agentID := range agentIDs {
		if conversationAgent, ok := conversationAgents[agentID.String()]; ok {
			results[agentID] = conversationAgent
		}
	}

	return results, nil
}

type conversationAgentCursor struct {
	ConversationID string    `json:"conversation_id"`
	UserID         string    `json:"user_id"`
	Time           time.Time `json:"time"`
	ID             string    `json:"id"`
}

func (q *conversationAgentQuery) List(ctx context.Context, scope query.ConversationAgentScope, pageSize int32, pageToken string) ([]common.ConversationAgentResult, string, error) {
	var (
		rows *sql.Rows
		err  error
	)
	if pageToken == "" {
		const query = `
		    SELECT
		        ca.id,
		        ca.agent_id,
		        ca.create_time
		    FROM conversation_agents ca
		    JOIN conversation_users me
		        ON me.conversation_id = ca.conversation_id
		    WHERE me.conversation_id = ?
		        AND me.user_id = ?
		    ORDER BY
		        ca.create_time ASC,
		        ca.id ASC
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

		var cursor conversationAgentCursor
		if unmarshalErr := json.Unmarshal(data, &cursor); unmarshalErr != nil ||
			cursor.ConversationID != scope.ConversationID.String() ||
			cursor.UserID != scope.UserID.String() ||
			cursor.Time.IsZero() ||
			cursor.ID == "" {
			return nil, "", common.ErrInvalidPageToken
		}

		const query = `
		    SELECT
		        ca.id,
		        ca.agent_id,
		        ca.create_time
		    FROM conversation_agents ca
		    JOIN conversation_users me
		        ON me.conversation_id = ca.conversation_id
		    WHERE me.conversation_id = ?
		        AND me.user_id = ?
		        AND (ca.create_time, ca.id) > (?, ?)
		    ORDER BY
		        ca.create_time ASC,
		        ca.id ASC
		    LIMIT ?
		`

		rows, err = executor(ctx, q.db).QueryContext(ctx, query,
			scope.ConversationID.String(),
			scope.UserID.String(),
			cursor.Time,
			cursor.ID,
			int64(pageSize)+1,
		)
	}
	if err != nil {
		q.log.ErrorContext(ctx,
			"failed to list conversation agents",
			slog.String("conversation_id", scope.ConversationID.String()),
			slog.String("user_id", scope.UserID.String()),
			slog.Int("page_size", int(pageSize)),
			slog.Any("error", err),
		)
		return nil, "", err
	}
	defer rows.Close()

	conversationAgents := make([]common.ConversationAgentResult, 0, pageSize)
	for rows.Next() {
		if len(conversationAgents) == int(pageSize) {
			nextCursor := conversationAgentCursor{
				ConversationID: scope.ConversationID.String(),
				UserID:         scope.UserID.String(),
				Time:           conversationAgents[len(conversationAgents)-1].CreateTime,
				ID:             conversationAgents[len(conversationAgents)-1].ID,
			}

			data, err := json.Marshal(nextCursor)
			if err != nil {
				q.log.ErrorContext(ctx,
					"failed to marshal conversation agent page token",
					slog.String("conversation_id", scope.ConversationID.String()),
					slog.String("user_id", scope.UserID.String()),
					slog.Any("error", err),
				)
				return nil, "", err
			}

			return conversationAgents, base64.RawURLEncoding.EncodeToString(data), nil
		}

		conversationAgent, err := scanQueryConversationAgent(rows)
		if err != nil {
			q.log.ErrorContext(ctx,
				"failed to scan conversation agent during list",
				slog.Any("error", err),
			)
			return nil, "", err
		}

		conversationAgents = append(conversationAgents, conversationAgent)
	}
	if err := rows.Err(); err != nil {
		q.log.ErrorContext(ctx,
			"failed to iterate conversation agents during list",
			slog.Any("error", err),
		)
		return nil, "", err
	}

	return conversationAgents, "", nil
}

func scanQueryConversationAgent(scanner queryConversationAgentScanner) (common.ConversationAgentResult, error) {
	var (
		id         string
		agentID    string
		createTime time.Time
	)

	if err := scanner.Scan(
		&id,
		&agentID,
		&createTime,
	); err != nil {
		return common.ConversationAgentResult{}, err
	}

	return common.ConversationAgentResult{
		ID:         id,
		AgentID:    agentID,
		CreateTime: createTime,
	}, nil
}
