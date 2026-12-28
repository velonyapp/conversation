package command

import (
	"context"
	"errors"
	"time"

	"github.com/velonyapp/conversation/internal/application/common"
	"github.com/velonyapp/conversation/internal/application/port"
	"github.com/velonyapp/conversation/internal/domain/entity"
	"github.com/velonyapp/conversation/internal/domain/repo"
	"github.com/velonyapp/conversation/internal/domain/service"
	"github.com/velonyapp/conversation/internal/domain/vo"
)

type PromoteConversationUser struct {
	ActorID string

	ConversationID string
	TargetID       string
}

type PromoteConversationUserResult struct {
	ConversationUser common.ConversationUserResult
}

func (PromoteConversationUser) resultType() PromoteConversationUserResult {
	return PromoteConversationUserResult{}
}

type PromoteConversationUserHandler Handler[PromoteConversationUser, PromoteConversationUserResult]

type promoteConversationUserHandler struct {
	conversationUserRepo   repo.ConversationUser
	conversationUserPolicy *service.ConversationUserPolicy
	unitOfWork             port.UnitOfWork
}

func NewPromoteConversationUserHandler(
	conversationUserRepo repo.ConversationUser,
	conversationUserPolicy *service.ConversationUserPolicy,
	unitOfWork port.UnitOfWork,
) PromoteConversationUserHandler {
	return &promoteConversationUserHandler{
		conversationUserRepo:   conversationUserRepo,
		conversationUserPolicy: conversationUserPolicy,
		unitOfWork:             unitOfWork,
	}
}

func (h *promoteConversationUserHandler) Handle(
	ctx context.Context,
	cmd PromoteConversationUser,
) (PromoteConversationUserResult, error) {
	now := time.Now().UTC()

	actorID := vo.NewUserID(cmd.ActorID)

	conversationID, _ := vo.NewConversationID(cmd.ConversationID)

	actor, err := h.conversationUserRepo.FindByConversationIDAndUserID(ctx, conversationID, actorID)
	if err != nil {
		return PromoteConversationUserResult{}, err
	}
	if actor == nil {
		return PromoteConversationUserResult{}, common.ErrConversationUserNotFound
	}

	targetID, _ := vo.NewConversationUserID(cmd.TargetID)

	target, err := h.conversationUserRepo.FindByID(ctx, targetID)
	if err != nil {
		return PromoteConversationUserResult{}, err
	}
	if target == nil {
		return PromoteConversationUserResult{}, common.ErrConversationUserNotFound
	}

	if err := h.conversationUserPolicy.CanPromoteOther(actor, target); err != nil {
		if errors.Is(err, service.ErrCannotActOnSelf) {
			return PromoteConversationUserResult{}, common.ErrCannotActOnSelf
		}
		if errors.Is(err, service.ErrConversationMismatch) || errors.Is(err, service.ErrCannotPromoteOther) {
			return PromoteConversationUserResult{}, common.ErrForbidden
		}

		return PromoteConversationUserResult{}, err
	}

	if err := target.ChangeRole(vo.ConversationUserRoleAdmin, now); err != nil {
		if errors.Is(err, entity.ErrConversationUserRemoved) {
			return PromoteConversationUserResult{}, common.ErrConversationUserNotFound
		}

		return PromoteConversationUserResult{}, err
	}

	if err := h.unitOfWork.Do(ctx, func(ctx context.Context) error {
		if err := h.conversationUserRepo.Save(ctx, target); err != nil {
			if errors.Is(err, repo.ErrConversationUserVersionConflict) {
				return common.ErrVersionConflict
			}

			return err
		}

		return nil
	}); err != nil {
		return PromoteConversationUserResult{}, err
	}

	return PromoteConversationUserResult{
		ConversationUser: common.ConversationUserResult{
			ID:         target.ID().String(),
			UserID:     target.UserID().String(),
			Role:       target.Role().String(),
			CreateTime: target.CreateTime(),
			UpdateTime: target.UpdateTime(),
		},
	}, nil
}
