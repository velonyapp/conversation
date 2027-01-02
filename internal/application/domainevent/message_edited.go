package domainevent

import (
	"context"

	"github.com/velonyapp/conversation/internal/application/integrationevent"
	"github.com/velonyapp/conversation/internal/application/port"
	"github.com/velonyapp/conversation/internal/domain/event"
)

var _ Handler[event.MessageEdited] = (*MessageEditedHandler)(nil)

type MessageEditedHandler struct {
	eventPublisher port.EventPublisher
}

func NewMessageEditedHandler(
	eventPublisher port.EventPublisher,
) *MessageEditedHandler {
	return &MessageEditedHandler{
		eventPublisher: eventPublisher,
	}
}

func (h *MessageEditedHandler) Execute(ctx context.Context, domainEvent event.MessageEdited) error {
	var userID *string
	if vo := domainEvent.UserID(); vo != nil {
		value := vo.String()
		userID = &value
	}
	var agentID *string
	if vo := domainEvent.AgentID(); vo != nil {
		value := vo.String()
		agentID = &value
	}

	integrationEvent := integrationevent.NewMessageEdited(
		domainEvent.AggregateID(),
		domainEvent.EditTime(),
		domainEvent.ConversationID().String(),
		domainEvent.AuthorType().String(),
		userID,
		agentID,
		domainEvent.Content().String(),
		domainEvent.Version(),
	)

	return h.eventPublisher.Publish(ctx, integrationEvent)
}
