package command

import (
	"context"
	"fmt"
	"reflect"
	"sync"
)

func NewBus(
	createConversationHandler CreateConversationHandler,
	updateConversationHandler UpdateConversationHandler,
	deleteConversationHandler DeleteConversationHandler,
	joinConversationHandler JoinConversationHandler,
	leaveConversationHandler LeaveConversationHandler,
	addConversationUserHandler AddConversationUserHandler,
	kickConversationUserHandler KickConversationUserHandler,
	electConversationUserHandler ElectConversationUserHandler,
	promoteConversationUserHandler PromoteConversationUserHandler,
	demoteConversationUserHandler DemoteConversationUserHandler,
	addConversationAgentHandler AddConversationAgentHandler,
	removeConversationAgentHandler RemoveConversationAgentHandler,
	createConversationInviteHandler CreateConversationInviteHandler,
	deleteConversationInviteHandler DeleteConversationInviteHandler,
	createMessageHandler CreateMessageHandler,
	editMessageHandler EditMessageHandler,
	deleteMessageHandler DeleteMessageHandler,
	createUserHandler CreateUserHandler,
	deleteUserHandler DeleteUserHandler,
	createAgentHandler CreateAgentHandler,
	deleteAgentHandler DeleteAgentHandler,
) *Bus {
	bus := &Bus{}

	register(bus, createConversationHandler)
	register(bus, updateConversationHandler)
	register(bus, deleteConversationHandler)
	register(bus, joinConversationHandler)
	register(bus, leaveConversationHandler)
	register(bus, addConversationUserHandler)
	register(bus, kickConversationUserHandler)
	register(bus, electConversationUserHandler)
	register(bus, promoteConversationUserHandler)
	register(bus, demoteConversationUserHandler)
	register(bus, addConversationAgentHandler)
	register(bus, removeConversationAgentHandler)
	register(bus, createConversationInviteHandler)
	register(bus, deleteConversationInviteHandler)
	register(bus, createMessageHandler)
	register(bus, editMessageHandler)
	register(bus, deleteMessageHandler)
	register(bus, createUserHandler)
	register(bus, deleteUserHandler)
	register(bus, createAgentHandler)
	register(bus, deleteAgentHandler)

	return bus
}

type Bus struct {
	handlers sync.Map
}

func Send[R any, C Command[R]](ctx context.Context, bus *Bus, cmd C) (R, error) {
	var zero R

	raw, ok := bus.handlers.Load(typeOf[C]())
	if !ok {
		return zero, fmt.Errorf("no handler registered for %T", cmd)
	}

	result, err := raw.(erasedHandler)(ctx, cmd)
	if err != nil {
		return zero, err
	}

	return result.(R), nil
}

func register[R any, C Command[R]](bus *Bus, handler Handler[C, R]) {
	t := typeOf[C]()

	bus.handlers.Store(t, erasedHandler(func(ctx context.Context, cmd any) (any, error) {
		return handler.Handle(ctx, cmd.(C))
	}))
}

func typeOf[T any]() reflect.Type {
	return reflect.TypeOf((*T)(nil)).Elem()
}

type erasedHandler func(context.Context, any) (any, error)
