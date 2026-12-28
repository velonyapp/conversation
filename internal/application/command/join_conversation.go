package command

import (
	"context"
	"errors"
	"time"

	"github.com/velonyapp/conversation/internal/application/common"
	"github.com/velonyapp/conversation/internal/application/port"
	"github.com/velonyapp/conversation/internal/domain/entity"
	"github.com/velonyapp/conversation/internal/domain/repo"
	"github.com/velonyapp/conversation/internal/domain/vo"
)

type JoinConversation struct {
	ActorID string

	ConversationID string
	Code           string
}

type JoinConversationResult struct {
	Conversation common.ConversationResult
}

func (JoinConversation) resultType() JoinConversationResult {
	return JoinConversationResult{}
}

type JoinConversationHandler Handler[JoinConversation, JoinConversationResult]

type joinConversationHandler struct {
	conversationRepo       repo.Conversation
	userRepo               repo.User
	conversationUserRepo   repo.ConversationUser
	conversationInviteRepo repo.ConversationInvite
	unitOfWork             port.UnitOfWork
}

func NewJoinConversationHandler(
	conversationRepo repo.Conversation,
	userRepo repo.User,
	conversationUserRepo repo.ConversationUser,
	conversationInviteRepo repo.ConversationInvite,
	unitOfWork port.UnitOfWork,
) JoinConversationHandler {
	return &joinConversationHandler{
		conversationRepo:       conversationRepo,
		userRepo:               userRepo,
		conversationUserRepo:   conversationUserRepo,
		conversationInviteRepo: conversationInviteRepo,
		unitOfWork:             unitOfWork,
	}
}

func (h *joinConversationHandler) Handle(
	ctx context.Context,
	cmd JoinConversation,
) (JoinConversationResult, error) {
	now := time.Now().UTC()

	actorID := vo.NewUserID(cmd.ActorID)

	conversationID, _ := vo.NewConversationID(cmd.ConversationID)
	code, _ := vo.NewConversationInviteCode(cmd.Code)

	actor, err := h.userRepo.FindByID(ctx, actorID)
	if err != nil {
		return JoinConversationResult{}, err
	}
	if actor == nil {
		return JoinConversationResult{}, common.ErrUserNotFound
	}

	conversation, err := h.conversationRepo.FindByID(ctx, conversationID)
	if err != nil {
		return JoinConversationResult{}, err
	}
	if conversation == nil {
		return JoinConversationResult{}, common.ErrConversationNotFound
	}

	invite, err := h.conversationInviteRepo.FindByConversationIDAndCode(ctx,
		conversation.ID(),
		code,
	)
	if err != nil {
		return JoinConversationResult{}, err
	}
	if invite == nil {
		return JoinConversationResult{}, common.ErrConversationInviteNotFound
	}

	if err := invite.Use(now); err != nil {
		if errors.Is(err, entity.ErrConversationInviteDeleted) {
			return JoinConversationResult{}, common.ErrConversationInviteNotFound
		}
		if errors.Is(err, entity.ErrConversationInviteExpired) {
			return JoinConversationResult{}, common.ErrConversationInviteExpired
		}
		if errors.Is(err, entity.ErrConversationInviteExhausted) {
			return JoinConversationResult{}, common.ErrConversationInviteExhausted
		}

		return JoinConversationResult{}, err
	}

	conversationUser := entity.NewConversationUser(
		conversation.ID(),
		actor.ID(),
		vo.ConversationUserRoleMember,
		now,
	)

	if err := h.unitOfWork.Do(ctx, func(ctx context.Context) error {
		if err := h.conversationUserRepo.Save(ctx, conversationUser); err != nil {
			if errors.Is(err, repo.ErrConversationUserVersionConflict) {
				return common.ErrVersionConflict
			}

			return err
		}

		if err := h.conversationInviteRepo.Save(ctx, invite); err != nil {
			if errors.Is(err, repo.ErrConversationInviteVersionConflict) {
				return common.ErrVersionConflict
			}

			return err
		}

		return nil
	}); err != nil {
		if errors.Is(err, repo.ErrConversationUserAlreadyExists) {
			return JoinConversationResult{
				Conversation: common.ConversationResult{
					ID:          conversation.ID().String(),
					Title:       conversation.Title().String(),
					Description: conversation.Description().String(),
					CreateTime:  conversation.CreateTime(),
					UpdateTime:  conversation.UpdateTime(),
				},
			}, nil
		}

		return JoinConversationResult{}, err
	}

	return JoinConversationResult{
		Conversation: common.ConversationResult{
			ID:          conversation.ID().String(),
			Title:       conversation.Title().String(),
			Description: conversation.Description().String(),
			CreateTime:  conversation.CreateTime(),
			UpdateTime:  conversation.UpdateTime(),
		},
	}, nil
}
