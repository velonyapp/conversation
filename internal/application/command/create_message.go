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

type CreateMessage struct {
	ActorID string

	ConversationID string
	MessageID      string
	Content        string
}

type CreateMessageResult struct {
	Message common.MessageResult
}

func (CreateMessage) resultType() CreateMessageResult {
	return CreateMessageResult{}
}

type CreateMessageHandler Handler[CreateMessage, CreateMessageResult]

type createMessageHandler struct {
	conversationUserRepo   repo.ConversationUser
	messageRepo            repo.Message
	conversationUserPolicy *service.ConversationUserPolicy
	unitOfWork             port.UnitOfWork
}

func NewCreateMessageHandler(
	conversationUserRepo repo.ConversationUser,
	messageRepo repo.Message,
	conversationUserPolicy *service.ConversationUserPolicy,
	unitOfWork port.UnitOfWork,
) CreateMessageHandler {
	return &createMessageHandler{
		conversationUserRepo:   conversationUserRepo,
		messageRepo:            messageRepo,
		conversationUserPolicy: conversationUserPolicy,
		unitOfWork:             unitOfWork,
	}
}

func (h *createMessageHandler) Handle(
	ctx context.Context,
	cmd CreateMessage,
) (CreateMessageResult, error) {
	now := time.Now().UTC()

	actorID := vo.NewUserID(cmd.ActorID)

	conversationID, _ := vo.NewConversationID(cmd.ConversationID)

	actor, err := h.conversationUserRepo.FindByConversationIDAndUserID(ctx, conversationID, actorID)
	if err != nil {
		return CreateMessageResult{}, err
	}
	if actor == nil {
		return CreateMessageResult{}, common.ErrConversationUserNotFound
	}

	if err := h.conversationUserPolicy.CanSendMessage(actor); err != nil {
		return CreateMessageResult{}, err
	}

	messageID, err := vo.NewMessageID(cmd.MessageID)
	if err != nil {
		return CreateMessageResult{}, common.ErrInvalidMessageID
	}

	content, err := vo.NewMessageContent(cmd.Content)
	if err != nil {
		return CreateMessageResult{}, common.ErrInvalidMessageContent
	}

	message := entity.NewMessage(
		messageID,
		conversationID,
		&actorID,
		content,
		now,
	)

	if err := h.unitOfWork.Do(ctx, func(ctx context.Context) error {
		if err := h.messageRepo.Save(ctx, message); err != nil {
			if errors.Is(err, repo.ErrMessageVersionConflict) {
				return common.ErrVersionConflict
			}

			return err
		}

		return nil
	}); err != nil {
		return CreateMessageResult{}, err
	}

	messageResult := common.MessageResult{
		ID:             message.ID().String(),
		ConversationID: message.ConversationID().String(),
		Content:        message.Content().String(),
		CreateTime:     message.CreateTime(),
		UpdateTime:     message.UpdateTime(),
	}
	if message.HasUser() {
		value := message.UserID().String()
		messageResult.UserID = &value
	}

	return CreateMessageResult{
		Message: messageResult,
	}, nil
}
