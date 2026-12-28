package domainevent

import (
	"context"

	"github.com/velonyapp/conversation/internal/application/integrationevent"
	"github.com/velonyapp/conversation/internal/application/port"
	"github.com/velonyapp/conversation/internal/domain/event"
)

var _ Handler[event.ConversationAgentRemoved] = (*ConversationAgentRemovedHandler)(nil)

type ConversationAgentRemovedHandler struct {
	eventPublisher port.EventPublisher
}

func NewConversationAgentRemovedHandler(
	eventPublisher port.EventPublisher,
) *ConversationAgentRemovedHandler {
	return &ConversationAgentRemovedHandler{
		eventPublisher: eventPublisher,
	}
}

func (h *ConversationAgentRemovedHandler) Execute(ctx context.Context, domainEvent event.ConversationAgentRemoved) error {
	integrationEvent := integrationevent.NewConversationAgentRemoved(
		domainEvent.AggregateID(),
		domainEvent.RemoveTime(),
		domainEvent.ConversationID().String(),
		domainEvent.AgentID().String(),
	)

	return h.eventPublisher.Publish(ctx, integrationEvent)
}
