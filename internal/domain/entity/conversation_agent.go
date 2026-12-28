package entity

import (
	"time"

	"github.com/velonyapp/conversation/internal/domain/event"
	"github.com/velonyapp/conversation/internal/domain/vo"
)

type ConversationAgent struct {
	id             vo.ConversationAgentID
	conversationID vo.ConversationID
	agentID        vo.AgentID
	createTime     time.Time
	removeTime     *time.Time

	domainEvents []event.DomainEvent

	isNew   bool
	isDirty bool
}

func NewConversationAgent(
	conversationID vo.ConversationID,
	agentID vo.AgentID,
	now time.Time,
) *ConversationAgent {
	c := &ConversationAgent{
		id:             vo.GenerateConversationAgentID(),
		conversationID: conversationID,
		agentID:        agentID,
		createTime:     now,

		isNew:   true,
		isDirty: true,
	}

	c.recordEvent(
		event.NewConversationAgentAdded(
			c.id,
			c.conversationID,
			c.agentID,
			c.createTime,
		),
	)

	return c
}

func ReconstituteConversationAgent(
	id vo.ConversationAgentID,
	conversationID vo.ConversationID,
	agentID vo.AgentID,
	createTime time.Time,
	removeTime *time.Time,
) *ConversationAgent {
	c := &ConversationAgent{
		id:             id,
		conversationID: conversationID,
		agentID:        agentID,
		createTime:     createTime,
	}
	if removeTime != nil {
		value := *removeTime
		c.removeTime = &value
	}

	return c
}

func (c *ConversationAgent) ID() vo.ConversationAgentID {
	return c.id
}

func (c *ConversationAgent) ConversationID() vo.ConversationID {
	return c.conversationID
}

func (c *ConversationAgent) AgentID() vo.AgentID {
	return c.agentID
}

func (c *ConversationAgent) CreateTime() time.Time {
	return c.createTime
}

func (c *ConversationAgent) RemoveTime() *time.Time {
	if c.removeTime == nil {
		return nil
	}

	value := *c.removeTime
	return &value
}

func (c *ConversationAgent) IsRemoved() bool {
	return c.removeTime != nil
}

func (c *ConversationAgent) Remove(now time.Time) error {
	if c.IsRemoved() {
		return nil
	}

	c.removeTime = &now
	c.isDirty = true

	c.recordEvent(
		event.NewConversationAgentRemoved(
			c.id,
			c.conversationID,
			c.agentID,
			*c.removeTime,
		),
	)

	return nil
}

func (c *ConversationAgent) PullEvents() []event.DomainEvent {
	pulled := c.domainEvents
	c.domainEvents = nil
	return pulled
}

func (c *ConversationAgent) recordEvent(domainEvent event.DomainEvent) {
	c.domainEvents = append(c.domainEvents, domainEvent)
}

func (c *ConversationAgent) IsNew() bool {
	return c.isNew
}

func (c *ConversationAgent) IsDirty() bool {
	return c.isDirty
}

func (c *ConversationAgent) MarkPersisted() {
	c.isNew = false
	c.isDirty = false
}
