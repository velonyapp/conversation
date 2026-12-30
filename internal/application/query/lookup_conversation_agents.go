package query

import (
	"context"

	"github.com/velonyapp/conversation/internal/application/common"
	"github.com/velonyapp/conversation/internal/domain/vo"
)

type LookupConversationAgents struct {
	ActorID string

	ConversationID       string
	ConversationAgentIDs []string
	AgentIDs             []string
}

type LookupConversationAgentsResult struct {
	ConversationAgents        map[string]common.ConversationAgentResult
	ConversationAgentsByAgent map[string]common.ConversationAgentResult
}

func (LookupConversationAgents) resultType() LookupConversationAgentsResult {
	return LookupConversationAgentsResult{}
}

type LookupConversationAgentsHandler Handler[LookupConversationAgents, LookupConversationAgentsResult]

type lookupConversationAgentsHandler struct {
	conversationAgentQuery ConversationAgent
}

func NewLookupConversationAgentsHandler(
	conversationAgentQuery ConversationAgent,
) LookupConversationAgentsHandler {
	return &lookupConversationAgentsHandler{
		conversationAgentQuery: conversationAgentQuery,
	}
}

func (h *lookupConversationAgentsHandler) Handle(
	ctx context.Context,
	qry LookupConversationAgents,
) (LookupConversationAgentsResult, error) {
	actorID := vo.NewUserID(qry.ActorID)

	conversationID, _ := vo.NewConversationID(qry.ConversationID)
	conversationAgentIDs := make([]vo.ConversationAgentID, len(qry.ConversationAgentIDs))
	for i, conversationAgentID := range qry.ConversationAgentIDs {
		id, _ := vo.NewConversationAgentID(conversationAgentID)
		conversationAgentIDs[i] = id
	}

	agentIDs := make([]vo.AgentID, len(qry.AgentIDs))
	for i, agentID := range qry.AgentIDs {
		agentIDs[i] = vo.NewAgentID(agentID)
	}

	scope := ConversationAgentScope{
		ConversationID: conversationID,
		UserID:         actorID,
	}

	conversationAgents, err := h.conversationAgentQuery.BatchFind(ctx, conversationAgentIDs, scope)
	if err != nil {
		return LookupConversationAgentsResult{}, err
	}

	conversationAgentsByAgent, err := h.conversationAgentQuery.BatchFindByAgent(ctx, agentIDs, scope)
	if err != nil {
		return LookupConversationAgentsResult{}, err
	}

	conversationAgentResults := make(map[string]common.ConversationAgentResult, len(conversationAgents))
	for i, conversationAgentID := range qry.ConversationAgentIDs {
		conversationAgent, ok := conversationAgents[conversationAgentIDs[i]]
		if !ok {
			continue
		}

		conversationAgentResults[conversationAgentID] = conversationAgent
	}

	conversationAgentByAgentResults := make(map[string]common.ConversationAgentResult, len(conversationAgentsByAgent))
	for i, agentID := range qry.AgentIDs {
		conversationAgent, ok := conversationAgentsByAgent[agentIDs[i]]
		if !ok {
			continue
		}

		conversationAgentByAgentResults[agentID] = conversationAgent
	}

	return LookupConversationAgentsResult{
		ConversationAgents:        conversationAgentResults,
		ConversationAgentsByAgent: conversationAgentByAgentResults,
	}, nil
}
