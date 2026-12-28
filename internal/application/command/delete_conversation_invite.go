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

type DeleteConversationInvite struct {
	ActorID string

	ConversationID       string
	ConversationInviteID string
}

type DeleteConversationInviteResult struct{}

func (DeleteConversationInvite) resultType() DeleteConversationInviteResult {
	return DeleteConversationInviteResult{}
}

type DeleteConversationInviteHandler Handler[DeleteConversationInvite, DeleteConversationInviteResult]

type deleteConversationInviteHandler struct {
	conversationUserRepo   repo.ConversationUser
	conversationInviteRepo repo.ConversationInvite
	conversationUserPolicy *service.ConversationUserPolicy
	unitOfWork             port.UnitOfWork
}

func NewDeleteConversationInviteHandler(
	conversationUserRepo repo.ConversationUser,
	conversationInviteRepo repo.ConversationInvite,
	conversationUserPolicy *service.ConversationUserPolicy,
	unitOfWork port.UnitOfWork,
) DeleteConversationInviteHandler {
	return &deleteConversationInviteHandler{
		conversationUserRepo:   conversationUserRepo,
		conversationInviteRepo: conversationInviteRepo,
		conversationUserPolicy: conversationUserPolicy,
		unitOfWork:             unitOfWork,
	}
}

func (h *deleteConversationInviteHandler) Handle(
	ctx context.Context,
	cmd DeleteConversationInvite,
) (DeleteConversationInviteResult, error) {
	now := time.Now().UTC()

	actorID := vo.NewUserID(cmd.ActorID)

	conversationID, _ := vo.NewConversationID(cmd.ConversationID)

	actor, err := h.conversationUserRepo.FindByConversationIDAndUserID(ctx,
		conversationID,
		actorID,
	)
	if err != nil {
		return DeleteConversationInviteResult{}, err
	}
	if actor == nil {
		return DeleteConversationInviteResult{}, common.ErrConversationUserNotFound
	}

	inviteID, _ := vo.NewConversationInviteID(cmd.ConversationInviteID)

	invite, err := h.conversationInviteRepo.FindByID(ctx, inviteID)
	if err != nil {
		return DeleteConversationInviteResult{}, err
	}
	if invite == nil {
		return DeleteConversationInviteResult{}, common.ErrConversationInviteNotFound
	}

	if err := h.conversationUserPolicy.CanDeleteConversationInvite(actor, invite); err != nil {
		if errors.Is(err, service.ErrConversationMismatch) || errors.Is(err, service.ErrCannotDeleteConversationInvite) {
			return DeleteConversationInviteResult{}, common.ErrForbidden
		}

		return DeleteConversationInviteResult{}, err
	}

	if err := invite.Delete(now); err != nil {
		return DeleteConversationInviteResult{}, err
	}

	if err := h.unitOfWork.Do(ctx, func(ctx context.Context) error {
		if err := h.conversationInviteRepo.Save(ctx, invite); err != nil {
			if errors.Is(err, repo.ErrConversationInviteVersionConflict) {
				return common.ErrVersionConflict
			}

			return err
		}

		return nil
	}); err != nil {
		return DeleteConversationInviteResult{}, err
	}

	return DeleteConversationInviteResult{}, nil
}
