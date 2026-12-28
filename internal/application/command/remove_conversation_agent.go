package command

import (
	"context"
	"errors"
	"time"

	"github.com/velonyapp/conversation/internal/application/common"
	"github.com/velonyapp/conversation/internal/application/port"
	"github.com/velonyapp/conversation/internal/domain/repo"
	"github.com/velonyapp/conversation/internal/domain/service"
	"github.com/velonyapp/conversation/internal/domain/vo"
)

type RemoveConversationAgent struct {
	ActorID string

	ConversationID string
	TargetID       string
}

type RemoveConversationAgentResult struct {
}

func (RemoveConversationAgent) resultType() RemoveConversationAgentResult {
	return RemoveConversationAgentResult{}
}

type RemoveConversationAgentHandler Handler[RemoveConversationAgent, RemoveConversationAgentResult]

type removeConversationAgentHandler struct {
	conversationUserRepo   repo.ConversationUser
	conversationAgentRepo  repo.ConversationAgent
	conversationUserPolicy *service.ConversationUserPolicy
	unitOfWork             port.UnitOfWork
}

func NewRemoveConversationAgentHandler(
	conversationUserRepo repo.ConversationUser,
	conversationAgentRepo repo.ConversationAgent,
	conversationUserPolicy *service.ConversationUserPolicy,
	unitOfWork port.UnitOfWork,
) RemoveConversationAgentHandler {
	return &removeConversationAgentHandler{
		conversationUserRepo:   conversationUserRepo,
		conversationAgentRepo:  conversationAgentRepo,
		conversationUserPolicy: conversationUserPolicy,
		unitOfWork:             unitOfWork,
	}
}

func (h *removeConversationAgentHandler) Handle(
	ctx context.Context,
	cmd RemoveConversationAgent,
) (RemoveConversationAgentResult, error) {
	now := time.Now().UTC()

	actorID := vo.NewUserID(cmd.ActorID)

	conversationID, _ := vo.NewConversationID(cmd.ConversationID)

	actor, err := h.conversationUserRepo.FindByConversationIDAndUserID(ctx, conversationID, actorID)
	if err != nil {
		return RemoveConversationAgentResult{}, err
	}
	if actor == nil {
		return RemoveConversationAgentResult{}, common.ErrConversationUserNotFound
	}

	targetID, _ := vo.NewConversationAgentID(cmd.TargetID)

	target, err := h.conversationAgentRepo.FindByID(ctx, targetID)
	if err != nil {
		return RemoveConversationAgentResult{}, err
	}
	if target == nil {
		return RemoveConversationAgentResult{}, common.ErrConversationAgentNotFound
	}

	if err := h.conversationUserPolicy.CanRemoveAgent(actor, target); err != nil {
		if errors.Is(err, service.ErrConversationMismatch) || errors.Is(err, service.ErrCannotRemoveAgent) {
			return RemoveConversationAgentResult{}, common.ErrForbidden
		}

		return RemoveConversationAgentResult{}, err
	}

	if err := target.Remove(now); err != nil {
		return RemoveConversationAgentResult{}, err
	}

	if err := h.unitOfWork.Do(ctx, func(ctx context.Context) error {
		if err := h.conversationAgentRepo.Save(ctx, target); err != nil {
			return err
		}

		return nil
	}); err != nil {
		return RemoveConversationAgentResult{}, err
	}

	return RemoveConversationAgentResult{}, nil
}
