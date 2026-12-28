package event

import (
	"time"

	"github.com/velonyapp/conversation/internal/domain/vo"
)

var _ DomainEvent = (*ConversationAgentRemoved)(nil)

type ConversationAgentRemoved struct {
	BaseDomainEvent

	conversationID vo.ConversationID
	agentID        vo.AgentID
	removeTime     time.Time
}

func NewConversationAgentRemoved(
	id vo.ConversationAgentID,
	conversationID vo.ConversationID,
	agentID vo.AgentID,
	removeTime time.Time,
) ConversationAgentRemoved {
	return ConversationAgentRemoved{
		BaseDomainEvent: NewBaseDomainEvent(id.String()),

		conversationID: conversationID,
		agentID:        agentID,
		removeTime:     removeTime,
	}
}

func (e ConversationAgentRemoved) ConversationID() vo.ConversationID {
	return e.conversationID
}

func (e ConversationAgentRemoved) AgentID() vo.AgentID {
	return e.agentID
}

func (e ConversationAgentRemoved) RemoveTime() time.Time {
	return e.removeTime
}
