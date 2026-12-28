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

type UpdateConversation struct {
	ActorID string

	ConversationID string
	Title          *string
	Description    *string
}

type UpdateConversationResult struct {
	Conversation common.ConversationResult
}

func (UpdateConversation) resultType() UpdateConversationResult {
	return UpdateConversationResult{}
}

type UpdateConversationHandler Handler[UpdateConversation, UpdateConversationResult]

type updateConversationHandler struct {
	conversationRepo       repo.Conversation
	conversationUserRepo   repo.ConversationUser
	conversationUserPolicy *service.ConversationUserPolicy
	unitOfWork             port.UnitOfWork
}

func NewUpdateConversationHandler(
	conversationRepo repo.Conversation,
	conversationUserRepo repo.ConversationUser,
	conversationUserPolicy *service.ConversationUserPolicy,
	unitOfWork port.UnitOfWork,
) UpdateConversationHandler {
	return &updateConversationHandler{
		conversationRepo:       conversationRepo,
		conversationUserRepo:   conversationUserRepo,
		conversationUserPolicy: conversationUserPolicy,
		unitOfWork:             unitOfWork,
	}
}

func (h *updateConversationHandler) Handle(
	ctx context.Context,
	cmd UpdateConversation,
) (UpdateConversationResult, error) {
	now := time.Now().UTC()

	actorID := vo.NewUserID(cmd.ActorID)

	conversationID, _ := vo.NewConversationID(cmd.ConversationID)

	actor, err := h.conversationUserRepo.FindByConversationIDAndUserID(ctx, conversationID, actorID)
	if err != nil {
		return UpdateConversationResult{}, err
	}
	if actor == nil {
		return UpdateConversationResult{}, common.ErrConversationUserNotFound
	}

	if err := h.conversationUserPolicy.CanUpdateConversation(actor); err != nil {
		if errors.Is(err, service.ErrCannotUpdateConversation) {
			return UpdateConversationResult{}, common.ErrForbidden
		}

		return UpdateConversationResult{}, err
	}

	conversation, err := h.conversationRepo.FindByID(ctx, conversationID)
	if err != nil {
		return UpdateConversationResult{}, err
	}
	if conversation == nil {
		return UpdateConversationResult{}, common.ErrConversationNotFound
	}

	if cmd.Title != nil {
		title, err := vo.NewConversationTitle(*cmd.Title)
		if err != nil {
			return UpdateConversationResult{}, common.ErrInvalidConversationTitle
		}

		if err := conversation.ChangeTitle(title, now); err != nil {
			if errors.Is(err, entity.ErrConversationDeleted) {
				return UpdateConversationResult{}, common.ErrConversationNotFound
			}

			return UpdateConversationResult{}, err
		}
	}
	if cmd.Description != nil {
		description, err := vo.NewConversationDescription(*cmd.Description)
		if err != nil {
			return UpdateConversationResult{}, common.ErrInvalidConversationDescription
		}

		if err := conversation.ChangeDescription(description, now); err != nil {
			if errors.Is(err, entity.ErrConversationDeleted) {
				return UpdateConversationResult{}, common.ErrConversationNotFound
			}

			return UpdateConversationResult{}, err
		}
	}

	if err := h.unitOfWork.Do(ctx, func(ctx context.Context) error {
		if err := h.conversationRepo.Save(ctx, conversation); err != nil {
			if errors.Is(err, repo.ErrConversationVersionConflict) {
				return common.ErrVersionConflict
			}

			return err
		}

		return nil
	}); err != nil {
		return UpdateConversationResult{}, err
	}

	conversationResult := common.ConversationResult{
		ID:          conversation.ID().String(),
		Title:       conversation.Title().String(),
		Description: conversation.Description().String(),
		CreateTime:  conversation.CreateTime(),
		UpdateTime:  conversation.UpdateTime(),
	}

	return UpdateConversationResult{
		Conversation: conversationResult,
	}, nil
}
