package event

import (
	"time"

	"github.com/velonyapp/conversation/internal/domain/vo"
)

var _ DomainEvent = (*MessageCreated)(nil)

type MessageCreated struct {
	BaseDomainEvent

	conversationID vo.ConversationID
	authorType     vo.MessageAuthorType
	userID         *vo.UserID
	agentID        *vo.AgentID
	content        vo.MessageContent
	createTime     time.Time
	version        uint32
}

func NewMessageCreated(
	messageID vo.MessageID,
	conversationID vo.ConversationID,
	authorType vo.MessageAuthorType,
	userID *vo.UserID,
	agentID *vo.AgentID,
	content vo.MessageContent,
	createTime time.Time,
	version uint32,
) MessageCreated {
	e := MessageCreated{
		BaseDomainEvent: NewBaseDomainEvent(messageID.String()),

		conversationID: conversationID,
		authorType:     authorType,
		content:        content,
		createTime:     createTime,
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

func (e MessageCreated) ConversationID() vo.ConversationID {
	return e.conversationID
}

func (e MessageCreated) AuthorType() vo.MessageAuthorType {
	return e.authorType
}

func (e MessageCreated) UserID() *vo.UserID {
	if e.userID == nil {
		return nil
	}

	value := *e.userID
	return &value
}

func (e MessageCreated) AgentID() *vo.AgentID {
	if e.agentID == nil {
		return nil
	}

	value := *e.agentID
	return &value
}

func (e MessageCreated) Content() vo.MessageContent {
	return e.content
}

func (e MessageCreated) CreateTime() time.Time {
	return e.createTime
}

func (e MessageCreated) Version() uint32 {
	return e.version
}
