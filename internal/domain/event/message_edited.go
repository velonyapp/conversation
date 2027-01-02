package event

import (
	"time"

	"github.com/velonyapp/conversation/internal/domain/vo"
)

var _ DomainEvent = (*MessageEdited)(nil)

type MessageEdited struct {
	BaseDomainEvent

	conversationID vo.ConversationID
	authorType     vo.MessageAuthorType
	userID         *vo.UserID
	agentID        *vo.AgentID
	content        vo.MessageContent
	editTime       time.Time
	version        uint32
}

func NewMessageEdited(
	messageID vo.MessageID,
	conversationID vo.ConversationID,
	authorType vo.MessageAuthorType,
	userID *vo.UserID,
	agentID *vo.AgentID,
	content vo.MessageContent,
	editTime time.Time,
	version uint32,
) MessageEdited {
	e := MessageEdited{
		BaseDomainEvent: NewBaseDomainEvent(messageID.String()),

		conversationID: conversationID,
		authorType:     authorType,
		content:        content,
		editTime:       editTime,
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

func (e MessageEdited) ConversationID() vo.ConversationID {
	return e.conversationID
}

func (e MessageEdited) AuthorType() vo.MessageAuthorType {
	return e.authorType
}

func (e MessageEdited) UserID() *vo.UserID {
	if e.userID == nil {
		return nil
	}

	value := *e.userID
	return &value
}

func (e MessageEdited) AgentID() *vo.AgentID {
	if e.agentID == nil {
		return nil
	}

	value := *e.agentID
	return &value
}

func (e MessageEdited) Content() vo.MessageContent {
	return e.content
}

func (e MessageEdited) EditTime() time.Time {
	return e.editTime
}

func (e MessageEdited) Version() uint32 {
	return e.version
}
