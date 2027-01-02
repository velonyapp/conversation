package integrationevent

import "time"

var _ IntegrationEvent = (*MessageDeleted)(nil)

type MessageDeleted struct {
	BaseIntegrationEvent

	conversationID string
	authorType     string
	userID         *string
	agentID        *string
}

func NewMessageDeleted(
	aggregateID string,
	occurTime time.Time,
	conversationID string,
	authorType string,
	userID *string,
	agentID *string,
) MessageDeleted {
	e := MessageDeleted{
		BaseIntegrationEvent: NewBaseIntegrationEvent(aggregateID, occurTime),

		conversationID: conversationID,
		authorType:     authorType,
	}
	if userID != nil {
		value := *userID
		e.userID = &value
	}
	if agentID != nil {
		value := *agentID
		e.agentID = &value
	}

	return e
}

func (e MessageDeleted) Type() string {
	return "conversation.message.deleted"
}

func (e MessageDeleted) AggregateType() string {
	return "message"
}

func (e MessageDeleted) ConversationID() string {
	return e.conversationID
}

func (e MessageDeleted) AuthorType() string {
	return e.authorType
}

func (e MessageDeleted) UserID() *string {
	if e.userID == nil {
		return nil
	}

	value := *e.userID
	return &value
}

func (e MessageDeleted) AgentID() *string {
	if e.agentID == nil {
		return nil
	}

	value := *e.agentID
	return &value
}
