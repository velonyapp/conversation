package event

import (
	"time"

	"github.com/velonyapp/conversation/internal/domain/vo"
)

var _ DomainEvent = (*MessageDeleted)(nil)

type MessageDeleted struct {
	BaseDomainEvent

	conversationID vo.ConversationID
	authorType     vo.MessageAuthorType
	userID         *vo.UserID
	agentID        *vo.AgentID
	deleteTime     time.Time
}

func NewMessageDeleted(
	messageID vo.MessageID,
	conversationID vo.ConversationID,
	authorType vo.MessageAuthorType,
	userID *vo.UserID,
	agentID *vo.AgentID,
	deleteTime time.Time,
) MessageDeleted {
	e := MessageDeleted{
		BaseDomainEvent: NewBaseDomainEvent(messageID.String()),

		conversationID: conversationID,
		authorType:     authorType,
		deleteTime:     deleteTime,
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

func (e MessageDeleted) ConversationID() vo.ConversationID {
	return e.conversationID
}

func (e MessageDeleted) AuthorType() vo.MessageAuthorType {
	return e.authorType
}

func (e MessageDeleted) UserID() *vo.UserID {
	if e.userID == nil {
		return nil
	}

	value := *e.userID
	return &value
}

func (e MessageDeleted) AgentID() *vo.AgentID {
	if e.agentID == nil {
		return nil
	}

	value := *e.agentID
	return &value
}

func (e MessageDeleted) DeleteTime() time.Time {
	return e.deleteTime
}
