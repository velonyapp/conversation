package query

import (
	"context"

	"github.com/velonyapp/conversation/internal/application/common"
	"github.com/velonyapp/conversation/internal/domain/vo"
)

type BatchGetConversationAgents struct {
	ActorID string

	ConversationID       string
	ConversationAgentIDs []string
}

type BatchGetConversationAgentsResult struct {
	ConversationAgents []common.ConversationAgentResult
}

func (BatchGetConversationAgents) resultType() BatchGetConversationAgentsResult {
	return BatchGetConversationAgentsResult{}
}

type BatchGetConversationAgentsHandler Handler[BatchGetConversationAgents, BatchGetConversationAgentsResult]

type batchGetConversationAgentsHandler struct {
	conversationAgentQuery ConversationAgent
}

func NewBatchGetConversationAgentsHandler(
	conversationAgentQuery ConversationAgent,
) BatchGetConversationAgentsHandler {
	return &batchGetConversationAgentsHandler{
		conversationAgentQuery: conversationAgentQuery,
	}
}

func (h *batchGetConversationAgentsHandler) Handle(
	ctx context.Context,
	qry BatchGetConversationAgents,
) (BatchGetConversationAgentsResult, error) {
	actorID := vo.NewUserID(qry.ActorID)

	conversationID, _ := vo.NewConversationID(qry.ConversationID)
	conversationAgentIDs := make([]vo.ConversationAgentID, len(qry.ConversationAgentIDs))
	for i, conversationAgentID := range qry.ConversationAgentIDs {
		id, _ := vo.NewConversationAgentID(conversationAgentID)
		conversationAgentIDs[i] = id
	}

	conversationAgents, err := h.conversationAgentQuery.BatchFind(ctx,
		conversationAgentIDs,
		ConversationAgentScope{
			ConversationID: conversationID,
			UserID:         actorID,
		},
	)
	if err != nil {
		return BatchGetConversationAgentsResult{}, err
	}

	conversationAgentResults := make([]common.ConversationAgentResult, len(qry.ConversationAgentIDs))
	for i, conversationAgentID := range conversationAgentIDs {
		conversationAgent, ok := conversationAgents[conversationAgentID]
		if !ok {
			return BatchGetConversationAgentsResult{}, common.ErrConversationAgentNotFound
		}

		conversationAgentResults[i] = conversationAgent
	}

	return BatchGetConversationAgentsResult{
		ConversationAgents: conversationAgentResults,
	}, nil
}
