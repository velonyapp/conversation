package event

import (
	"time"

	"github.com/velonyapp/conversation/internal/domain/vo"
)

var _ DomainEvent = (*ConversationAgentAdded)(nil)

type ConversationAgentAdded struct {
	BaseDomainEvent

	conversationID vo.ConversationID
	agentID        vo.AgentID
	addTime        time.Time
}

func NewConversationAgentAdded(
	id vo.ConversationAgentID,
	conversationID vo.ConversationID,
	agentID vo.AgentID,
	addTime time.Time,
) ConversationAgentAdded {
	return ConversationAgentAdded{
		BaseDomainEvent: NewBaseDomainEvent(id.String()),

		conversationID: conversationID,
		agentID:        agentID,
		addTime:        addTime,
	}
}

func (e ConversationAgentAdded) ConversationID() vo.ConversationID {
	return e.conversationID
}

func (e ConversationAgentAdded) AgentID() vo.AgentID {
	return e.agentID
}

func (e ConversationAgentAdded) AddTime() time.Time {
	return e.addTime
}
