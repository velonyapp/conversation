package integrationevent

import "time"

var _ IntegrationEvent = (*MessageCreated)(nil)

type MessageCreated struct {
	BaseIntegrationEvent

	conversationID string
	authorType     string
	userID         *string
	agentID        *string
	content        string
	version        uint32
}

func NewMessageCreated(
	aggregateID string,
	occurTime time.Time,
	conversationID string,
	authorType string,
	userID *string,
	agentID *string,
	content string,
	version uint32,
) MessageCreated {
	e := MessageCreated{
		BaseIntegrationEvent: NewBaseIntegrationEvent(aggregateID, occurTime),

		conversationID: conversationID,
		authorType:     authorType,
		content:        content,
		version:        version,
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

func (e MessageCreated) Type() string {
	return "conversation.message.created"
}

func (e MessageCreated) AggregateType() string {
	return "message"
}

func (e MessageCreated) ConversationID() string {
	return e.conversationID
}

func (e MessageCreated) AuthorType() string {
	return e.authorType
}

func (e MessageCreated) UserID() *string {
	if e.userID == nil {
		return nil
	}

	value := *e.userID
	return &value
}

func (e MessageCreated) AgentID() *string {
	if e.agentID == nil {
		return nil
	}

	value := *e.agentID
	return &value
}

func (e MessageCreated) Content() string {
	return e.content
}

func (e MessageCreated) Version() uint32 {
	return e.version
}
