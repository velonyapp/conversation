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
	AgentID        *string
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
	conversationAgentRepo  repo.ConversationAgent
	messageRepo            repo.Message
	conversationUserPolicy *service.ConversationUserPolicy
	unitOfWork             port.UnitOfWork
}

func NewCreateMessageHandler(
	conversationUserRepo repo.ConversationUser,
	conversationAgentRepo repo.ConversationAgent,
	messageRepo repo.Message,
	conversationUserPolicy *service.ConversationUserPolicy,
	unitOfWork port.UnitOfWork,
) CreateMessageHandler {
	return &createMessageHandler{
		conversationUserRepo:   conversationUserRepo,
		conversationAgentRepo:  conversationAgentRepo,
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

	var conversationAgent *entity.ConversationAgent
	if cmd.AgentID != nil {
		agentID := vo.NewAgentID(*cmd.AgentID)

		conversationAgent, err = h.conversationAgentRepo.FindByConversationIDAndAgentID(ctx, conversationID, agentID)
		if err != nil {
			return CreateMessageResult{}, err
		}
		if conversationAgent == nil {
			return CreateMessageResult{}, common.ErrConversationAgentNotFound
		}
	}

	messageID, err := vo.NewMessageID(cmd.MessageID)
	if err != nil {
		return CreateMessageResult{}, common.ErrInvalidMessageID
	}

	content, err := vo.NewMessageContent(cmd.Content)
	if err != nil {
		return CreateMessageResult{}, common.ErrInvalidMessageContent
	}

	var (
		authorType vo.MessageAuthorType
		userID     *vo.UserID
		agentID    *vo.AgentID
	)
	if conversationAgent != nil {
		authorType = vo.MessageAuthorTypeAgent
		value := conversationAgent.AgentID()
		agentID = &value
	} else {
		authorType = vo.MessageAuthorTypeUser
		value := actor.UserID()
		userID = &value
	}

	message, err := entity.NewMessage(
		messageID,
		conversationID,
		authorType,
		userID,
		agentID,
		content,
		now,
	)
	if err != nil {
		return CreateMessageResult{}, err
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
		return CreateMessageResult{}, err
	}

	messageResult := common.MessageResult{
		ID:             message.ID().String(),
		ConversationID: message.ConversationID().String(),
		AuthorType:     message.AuthorType().String(),
		Content:        message.Content().String(),
		CreateTime:     message.CreateTime(),
		UpdateTime:     message.UpdateTime(),
	}
	if message.HasUser() {
		value := message.UserID().String()
		messageResult.UserID = &value
	}
	if message.HasAgent() {
		value := message.AgentID().String()
		messageResult.AgentID = &value
	}

	return CreateMessageResult{
		Message: messageResult,
	}, nil
}
