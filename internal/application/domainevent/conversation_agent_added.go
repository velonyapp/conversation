package domainevent

import (
	"context"

	"github.com/velonyapp/conversation/internal/application/integrationevent"
	"github.com/velonyapp/conversation/internal/application/port"
	"github.com/velonyapp/conversation/internal/domain/event"
)

var _ Handler[event.ConversationAgentAdded] = (*ConversationAgentAddedHandler)(nil)

type ConversationAgentAddedHandler struct {
	eventPublisher port.EventPublisher
}

func NewConversationAgentAddedHandler(
	eventPublisher port.EventPublisher,
) *ConversationAgentAddedHandler {
	return &ConversationAgentAddedHandler{
		eventPublisher: eventPublisher,
	}
}

func (h *ConversationAgentAddedHandler) Execute(ctx context.Context, domainEvent event.ConversationAgentAdded) error {
	integrationEvent := integrationevent.NewConversationAgentAdded(
		domainEvent.AggregateID(),
		domainEvent.AddTime(),
		domainEvent.ConversationID().String(),
		domainEvent.AgentID().String(),
	)

	return h.eventPublisher.Publish(ctx, integrationEvent)
}
