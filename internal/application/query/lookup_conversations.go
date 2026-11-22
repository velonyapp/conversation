package query

import (
	"context"

	"github.com/velonyapp/conversation/internal/application/common"
	"github.com/velonyapp/conversation/internal/domain/vo"
)

type LookupConversations struct {
	ActorID string

	ConversationIDs []string
}

type LookupConversationsResult struct {
	Conversations map[string]common.ConversationResult
}

func (LookupConversations) resultType() LookupConversationsResult {
	return LookupConversationsResult{}
}

type LookupConversationsHandler Handler[LookupConversations, LookupConversationsResult]

type lookupConversationsHandler struct {
	conversationQuery Conversation
}

func NewLookupConversationsHandler(
	conversationQuery Conversation,
) LookupConversationsHandler {
	return &lookupConversationsHandler{
		conversationQuery: conversationQuery,
	}
}

func (h *lookupConversationsHandler) Handle(
	ctx context.Context,
	qry LookupConversations,
) (LookupConversationsResult, error) {
	actorID := vo.NewUserID(qry.ActorID)

	conversationIDs := make([]vo.ConversationID, len(qry.ConversationIDs))
	for i, conversationID := range qry.ConversationIDs {
		conversationIDs[i], _ = vo.NewConversationID(conversationID)
	}

	conversations, err := h.conversationQuery.BatchFind(ctx,
		conversationIDs,
		ConversationScope{
			UserID: actorID,
		},
	)
	if err != nil {
		return LookupConversationsResult{}, err
	}

	conversationResults := make(map[string]common.ConversationResult, len(conversations))
	for conversationID, conversation := range conversations {
		conversationResults[conversationID.String()] = conversation
	}

	return LookupConversationsResult{
		Conversations: conversationResults,
	}, nil
}
