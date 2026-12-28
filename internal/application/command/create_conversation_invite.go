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

type CreateConversationInvite struct {
	ActorID string

	ConversationID string
	MaxUseCount    *int32
	TTL            *time.Duration
}

type CreateConversationInviteResult struct {
	ConversationInvite common.ConversationInviteResult
}

func (CreateConversationInvite) resultType() CreateConversationInviteResult {
	return CreateConversationInviteResult{}
}

type CreateConversationInviteHandler Handler[CreateConversationInvite, CreateConversationInviteResult]

type createConversationInviteHandler struct {
	conversationUserRepo   repo.ConversationUser
	conversationInviteRepo repo.ConversationInvite
	conversationUserPolicy *service.ConversationUserPolicy
	unitOfWork             port.UnitOfWork
}

func NewCreateConversationInviteHandler(
	conversationUserRepo repo.ConversationUser,
	conversationInviteRepo repo.ConversationInvite,
	conversationUserPolicy *service.ConversationUserPolicy,
	unitOfWork port.UnitOfWork,
) CreateConversationInviteHandler {
	return &createConversationInviteHandler{
		conversationUserRepo:   conversationUserRepo,
		conversationInviteRepo: conversationInviteRepo,
		conversationUserPolicy: conversationUserPolicy,
		unitOfWork:             unitOfWork,
	}
}

func (h *createConversationInviteHandler) Handle(
	ctx context.Context,
	cmd CreateConversationInvite,
) (CreateConversationInviteResult, error) {
	now := time.Now().UTC()

	actorID := vo.NewUserID(cmd.ActorID)

	conversationID, _ := vo.NewConversationID(cmd.ConversationID)

	actor, err := h.conversationUserRepo.FindByConversationIDAndUserID(ctx,
		conversationID,
		actorID,
	)
	if err != nil {
		return CreateConversationInviteResult{}, err
	}
	if actor == nil {
		return CreateConversationInviteResult{}, common.ErrConversationUserNotFound
	}

	if err := h.conversationUserPolicy.CanCreateConversationInvite(actor); err != nil {
		if errors.Is(err, service.ErrCannotCreateConversationInvite) {
			return CreateConversationInviteResult{}, common.ErrForbidden
		}

		return CreateConversationInviteResult{}, err
	}

	var expireTime *time.Time
	if cmd.TTL != nil {
		if *cmd.TTL <= 0 {
			return CreateConversationInviteResult{}, common.ErrInvalidConversationInviteTTL
		}
		value := now.Add(*cmd.TTL)
		expireTime = &value
	}

	code, err := vo.GenerateConversationInviteCode()
	if err != nil {
		return CreateConversationInviteResult{}, err
	}

	invite, err := entity.NewConversationInvite(
		conversationID,
		actor.UserID(),
		code,
		cmd.MaxUseCount,
		expireTime,
		now,
	)
	if err != nil {
		if errors.Is(err, entity.ErrConversationInviteMaxUseCountInvalid) {
			return CreateConversationInviteResult{}, common.ErrInvalidConversationInviteMaxUseCount
		}
		if errors.Is(err, entity.ErrConversationInviteExpireTimeInvalid) {
			return CreateConversationInviteResult{}, common.ErrInvalidConversationInviteTTL
		}

		return CreateConversationInviteResult{}, err
	}

	if err := h.unitOfWork.Do(ctx, func(ctx context.Context) error {
		if err := h.conversationInviteRepo.Save(ctx, invite); err != nil {
			if errors.Is(err, repo.ErrConversationInviteCodeConflict) {
				return common.ErrConversationInviteCodeConflict
			}
			if errors.Is(err, repo.ErrConversationInviteVersionConflict) {
				return common.ErrVersionConflict
			}

			return err
		}

		return nil
	}); err != nil {
		return CreateConversationInviteResult{}, err
	}

	var userID *string
	if invite.HasUser() {
		value := invite.UserID().String()
		userID = &value
	}

	return CreateConversationInviteResult{
		ConversationInvite: common.ConversationInviteResult{
			ID:             invite.ID().String(),
			ConversationID: invite.ConversationID().String(),
			UserID:         userID,
			Code:           invite.Code().String(),
			UseCount:       invite.UseCount(),
			MaxUseCount:    invite.MaxUseCount(),
			ExpireTime:     invite.ExpireTime(),
			Active:         !invite.IsExpired(now) && !invite.IsExhausted(),
			CreateTime:     invite.CreateTime(),
			UpdateTime:     invite.UpdateTime(),
		},
	}, nil
}
