package query

import (
	"context"
	"fmt"
	"reflect"
	"sync"
)

func NewBus(
	getConversationHandler GetConversationHandler,
	listConversationsHandler ListConversationsHandler,
	batchGetConversationsHandler BatchGetConversationsHandler,
	lookupConversationsHandler LookupConversationsHandler,
	previewConversationHandler PreviewConversationHandler,
	getConversationUserHandler GetConversationUserHandler,
	listConversationUsersHandler ListConversationUsersHandler,
	batchGetConversationUsersHandler BatchGetConversationUsersHandler,
	lookupConversationUsersHandler LookupConversationUsersHandler,
	getConversationAgentHandler GetConversationAgentHandler,
	listConversationAgentsHandler ListConversationAgentsHandler,
	batchGetConversationAgentsHandler BatchGetConversationAgentsHandler,
	lookupConversationAgentsHandler LookupConversationAgentsHandler,
	listConversationInvitesHandler ListConversationInvitesHandler,
	getMessageHandler GetMessageHandler,
	listMessagesHandler ListMessagesHandler,
	batchGetMessagesHandler BatchGetMessagesHandler,
	lookupMessagesHandler LookupMessagesHandler,
) *Bus {
	bus := &Bus{}

	register(bus, getConversationHandler)
	register(bus, listConversationsHandler)
	register(bus, batchGetConversationsHandler)
	register(bus, lookupConversationsHandler)
	register(bus, previewConversationHandler)
	register(bus, getConversationUserHandler)
	register(bus, listConversationUsersHandler)
	register(bus, batchGetConversationUsersHandler)
	register(bus, lookupConversationUsersHandler)
	register(bus, getConversationAgentHandler)
	register(bus, listConversationAgentsHandler)
	register(bus, batchGetConversationAgentsHandler)
	register(bus, lookupConversationAgentsHandler)
	register(bus, listConversationInvitesHandler)
	register(bus, getMessageHandler)
	register(bus, listMessagesHandler)
	register(bus, batchGetMessagesHandler)
	register(bus, lookupMessagesHandler)

	return bus
}

type Bus struct {
	handlers sync.Map
}

func Send[R any, Q Query[R]](ctx context.Context, bus *Bus, query Q) (R, error) {
	var zero R

	raw, ok := bus.handlers.Load(typeOf[Q]())
	if !ok {
		return zero, fmt.Errorf("no handler registered for %T", query)
	}

	result, err := raw.(erasedHandler)(ctx, query)
	if err != nil {
		return zero, err
	}

	return result.(R), nil
}

func register[R any, Q Query[R]](bus *Bus, handler Handler[Q, R]) {
	t := typeOf[Q]()

	bus.handlers.Store(t, erasedHandler(func(ctx context.Context, query any) (any, error) {
		return handler.Handle(ctx, query.(Q))
	}))
}

func typeOf[T any]() reflect.Type {
	return reflect.TypeOf((*T)(nil)).Elem()
}

type erasedHandler func(context.Context, any) (any, error)
