package query

import (
	"context"

	"github.com/velonyapp/conversation/internal/application/common"
	"github.com/velonyapp/conversation/internal/domain/vo"
)

type ListConversationAgents struct {
	ActorID string

	ConversationID string
	PageSize       int32
	PageToken      string
}

type ListConversationAgentsResult struct {
	ConversationAgents []common.ConversationAgentResult
	NextPageToken      string
}

func (ListConversationAgents) resultType() ListConversationAgentsResult {
	return ListConversationAgentsResult{}
}

type ListConversationAgentsHandler Handler[ListConversationAgents, ListConversationAgentsResult]

type listConversationAgentsHandler struct {
	conversationAgentQuery ConversationAgent
}

func NewListConversationAgentsHandler(
	conversationAgentQuery ConversationAgent,
) ListConversationAgentsHandler {
	return &listConversationAgentsHandler{
		conversationAgentQuery: conversationAgentQuery,
	}
}

func (h *listConversationAgentsHandler) Handle(
	ctx context.Context,
	qry ListConversationAgents,
) (ListConversationAgentsResult, error) {
	actorID := vo.NewUserID(qry.ActorID)

	conversationID, _ := vo.NewConversationID(qry.ConversationID)

	conversationAgents, nextPageToken, err := h.conversationAgentQuery.List(ctx,
		ConversationAgentScope{
			ConversationID: conversationID,
			UserID:         actorID,
		},
		qry.PageSize,
		qry.PageToken,
	)
	if err != nil {
		return ListConversationAgentsResult{}, err
	}

	return ListConversationAgentsResult{
		ConversationAgents: conversationAgents,
		NextPageToken:      nextPageToken,
	}, nil
}
