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

type DeleteMessage struct {
	ActorID string

	ConversationID string
	MessageID      string
}

type DeleteMessageResult struct {
}

func (DeleteMessage) resultType() DeleteMessageResult {
	return DeleteMessageResult{}
}

type DeleteMessageHandler Handler[DeleteMessage, DeleteMessageResult]

type deleteMessageHandler struct {
	conversationUserRepo   repo.ConversationUser
	messageRepo            repo.Message
	conversationUserPolicy *service.ConversationUserPolicy
	unitOfWork             port.UnitOfWork
}

func NewDeleteMessageHandler(
	conversationUserRepo repo.ConversationUser,
	messageRepo repo.Message,
	conversationUserPolicy *service.ConversationUserPolicy,
	unitOfWork port.UnitOfWork,
) DeleteMessageHandler {
	return &deleteMessageHandler{
		conversationUserRepo:   conversationUserRepo,
		messageRepo:            messageRepo,
		conversationUserPolicy: conversationUserPolicy,
		unitOfWork:             unitOfWork,
	}
}

func (h *deleteMessageHandler) Handle(
	ctx context.Context,
	cmd DeleteMessage,
) (DeleteMessageResult, error) {
	now := time.Now().UTC()

	actorID := vo.NewUserID(cmd.ActorID)

	conversationID, _ := vo.NewConversationID(cmd.ConversationID)

	actor, err := h.conversationUserRepo.FindByConversationIDAndUserID(ctx, conversationID, actorID)
	if err != nil {
		return DeleteMessageResult{}, err
	}
	if actor == nil {
		return DeleteMessageResult{}, common.ErrConversationUserNotFound
	}

	messageID, _ := vo.NewMessageID(cmd.MessageID)

	message, err := h.messageRepo.FindByID(ctx, messageID)
	if err != nil {
		return DeleteMessageResult{}, err
	}
	if message == nil {
		return DeleteMessageResult{}, common.ErrMessageNotFound
	}

	if err := h.conversationUserPolicy.CanDeleteMessage(actor, message); err != nil {
		if errors.Is(err, service.ErrConversationMismatch) || errors.Is(err, service.ErrCannotDeleteMessage) {
			return DeleteMessageResult{}, common.ErrForbidden
		}

		return DeleteMessageResult{}, err
	}

	if err := message.Delete(now); err != nil {
		return DeleteMessageResult{}, err
	}

	if err := h.unitOfWork.Do(ctx, func(ctx context.Context) error {
		if err := h.messageRepo.Save(ctx, message); err != nil {
			if errors.Is(err, repo.ErrMessageVersionConflict) {
				return common.ErrVersionConflict
			}

			return err
		}

		return nil
	}); err != nil {
		return DeleteMessageResult{}, err
	}

	return DeleteMessageResult{}, nil
}
