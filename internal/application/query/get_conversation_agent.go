package query

import (
	"context"

	"github.com/velonyapp/conversation/internal/application/common"
	"github.com/velonyapp/conversation/internal/domain/vo"
)

type GetConversationAgent struct {
	ActorID string

	ConversationID      string
	ConversationAgentID string
}

type GetConversationAgentResult struct {
	ConversationAgent common.ConversationAgentResult
}

func (GetConversationAgent) resultType() GetConversationAgentResult {
	return GetConversationAgentResult{}
}

type GetConversationAgentHandler Handler[GetConversationAgent, GetConversationAgentResult]

type getConversationAgentHandler struct {
	conversationAgentQuery ConversationAgent
}

func NewGetConversationAgentHandler(
	conversationAgentQuery ConversationAgent,
) GetConversationAgentHandler {
	return &getConversationAgentHandler{
		conversationAgentQuery: conversationAgentQuery,
	}
}

func (h *getConversationAgentHandler) Handle(
	ctx context.Context,
	qry GetConversationAgent,
) (GetConversationAgentResult, error) {
	actorID := vo.NewUserID(qry.ActorID)

	conversationID, _ := vo.NewConversationID(qry.ConversationID)
	conversationAgentID, _ := vo.NewConversationAgentID(qry.ConversationAgentID)

	conversationAgent, err := h.conversationAgentQuery.Find(ctx,
		conversationAgentID,
		ConversationAgentScope{
			ConversationID: conversationID,
			UserID:         actorID,
		},
	)
	if err != nil {
		return GetConversationAgentResult{}, err
	}
	if conversationAgent == nil {
		return GetConversationAgentResult{}, common.ErrConversationAgentNotFound
	}

	return GetConversationAgentResult{
		ConversationAgent: *conversationAgent,
	}, nil
}
