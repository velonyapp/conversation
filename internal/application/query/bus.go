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
	getConversationUserHandler GetConversationUserHandler,
	listConversationUsersHandler ListConversationUsersHandler,
	batchGetConversationUsersHandler BatchGetConversationUsersHandler,
	lookupConversationUsersHandler LookupConversationUsersHandler,
	getMessageHandler GetMessageHandler,
	listMessagesHandler ListMessagesHandler,
	batchGetMessagesHandler BatchGetMessagesHandler,
	lookupMessagesHandler LookupMessagesHandler,
) *Bus {
	bus := &Bus{}

	Register(bus, getConversationHandler)
	Register(bus, listConversationsHandler)
	Register(bus, batchGetConversationsHandler)
	Register(bus, lookupConversationsHandler)
	Register(bus, getConversationUserHandler)
	Register(bus, listConversationUsersHandler)
	Register(bus, batchGetConversationUsersHandler)
	Register(bus, lookupConversationUsersHandler)
	Register(bus, getMessageHandler)
	Register(bus, listMessagesHandler)
	Register(bus, batchGetMessagesHandler)
	Register(bus, lookupMessagesHandler)

	return bus
}

type Bus struct {
	handlers sync.Map
}

func Register[R any, Q Query[R]](bus *Bus, handler Handler[Q, R]) {
	t := typeOf[Q]()

	bus.handlers.Store(t, erasedHandler(func(ctx context.Context, query any) (any, error) {
		return handler.Handle(ctx, query.(Q))
	}))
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

func typeOf[T any]() reflect.Type {
	return reflect.TypeOf((*T)(nil)).Elem()
}

type erasedHandler func(context.Context, any) (any, error)
