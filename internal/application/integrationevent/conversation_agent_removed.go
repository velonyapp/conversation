package integrationevent

import "time"

var _ IntegrationEvent = (*ConversationAgentRemoved)(nil)

type ConversationAgentRemoved struct {
	BaseIntegrationEvent

	conversationID string
	agentID        string
}

func NewConversationAgentRemoved(
	aggregateID string,
	occurTime time.Time,
	conversationID string,
	agentID string,
) ConversationAgentRemoved {
	return ConversationAgentRemoved{
		BaseIntegrationEvent: NewBaseIntegrationEvent(aggregateID, occurTime),

		conversationID: conversationID,
		agentID:        agentID,
	}
}

func (e ConversationAgentRemoved) Type() string {
	return "conversation.conversation-agent.removed"
}

func (e ConversationAgentRemoved) AggregateType() string {
	return "conversation-agent"
}

func (e ConversationAgentRemoved) ConversationID() string {
	return e.conversationID
}

func (e ConversationAgentRemoved) AgentID() string {
	return e.agentID
}
