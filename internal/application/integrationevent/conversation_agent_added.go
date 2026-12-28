package integrationevent

import "time"

var _ IntegrationEvent = (*ConversationAgentAdded)(nil)

type ConversationAgentAdded struct {
	BaseIntegrationEvent

	conversationID string
	agentID        string
}

func NewConversationAgentAdded(
	aggregateID string,
	occurTime time.Time,
	conversationID string,
	agentID string,
) ConversationAgentAdded {
	return ConversationAgentAdded{
		BaseIntegrationEvent: NewBaseIntegrationEvent(aggregateID, occurTime),

		conversationID: conversationID,
		agentID:        agentID,
	}
}

func (e ConversationAgentAdded) Type() string {
	return "conversation.conversation-agent.added"
}

func (e ConversationAgentAdded) AggregateType() string {
	return "conversation-agent"
}

func (e ConversationAgentAdded) ConversationID() string {
	return e.conversationID
}

func (e ConversationAgentAdded) AgentID() string {
	return e.agentID
}
