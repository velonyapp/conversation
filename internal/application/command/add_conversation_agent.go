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

type AddConversationAgent struct {
	ActorID string

	ConversationID string
	AgentID        string
}

type AddConversationAgentResult struct {
	ConversationAgent common.ConversationAgentResult
}

func (AddConversationAgent) resultType() AddConversationAgentResult {
	return AddConversationAgentResult{}
}

type AddConversationAgentHandler Handler[AddConversationAgent, AddConversationAgentResult]

type addConversationAgentHandler struct {
	agentRepo              repo.Agent
	conversationUserRepo   repo.ConversationUser
	conversationAgentRepo  repo.ConversationAgent
	conversationUserPolicy *service.ConversationUserPolicy
	unitOfWork             port.UnitOfWork
}

func NewAddConversationAgentHandler(
	agentRepo repo.Agent,
	conversationUserRepo repo.ConversationUser,
	conversationAgentRepo repo.ConversationAgent,
	conversationUserPolicy *service.ConversationUserPolicy,
	unitOfWork port.UnitOfWork,
) AddConversationAgentHandler {
	return &addConversationAgentHandler{
		agentRepo:              agentRepo,
		conversationUserRepo:   conversationUserRepo,
		conversationAgentRepo:  conversationAgentRepo,
		conversationUserPolicy: conversationUserPolicy,
		unitOfWork:             unitOfWork,
	}
}

func (h *addConversationAgentHandler) Handle(
	ctx context.Context,
	cmd AddConversationAgent,
) (AddConversationAgentResult, error) {
	now := time.Now().UTC()

	actorID := vo.NewUserID(cmd.ActorID)

	conversationID, _ := vo.NewConversationID(cmd.ConversationID)

	actor, err := h.conversationUserRepo.FindByConversationIDAndUserID(ctx,
		conversationID,
		actorID,
	)
	if err != nil {
		return AddConversationAgentResult{}, err
	}
	if actor == nil {
		return AddConversationAgentResult{}, common.ErrConversationUserNotFound
	}

	if err := h.conversationUserPolicy.CanAddAgent(actor); err != nil {
		if errors.Is(err, service.ErrCannotAddAgent) {
			return AddConversationAgentResult{}, common.ErrForbidden
		}

		return AddConversationAgentResult{}, err
	}

	agentID := vo.NewAgentID(cmd.AgentID)

	agent, err := h.agentRepo.FindByID(ctx, agentID)
	if err != nil {
		return AddConversationAgentResult{}, err
	}
	if agent == nil {
		return AddConversationAgentResult{}, common.ErrAgentNotFound
	}

	conversationAgent := entity.NewConversationAgent(
		conversationID,
		agent.ID(),
		now,
	)

	if err := h.unitOfWork.Do(ctx, func(ctx context.Context) error {
		if err := h.conversationAgentRepo.Save(ctx, conversationAgent); err != nil {
			if errors.Is(err, repo.ErrConversationAgentAlreadyExists) {
				return common.ErrConversationAgentAlreadyExists
			}

			return err
		}

		return nil
	}); err != nil {
		return AddConversationAgentResult{}, err
	}

	return AddConversationAgentResult{
		ConversationAgent: common.ConversationAgentResult{
			ID:         conversationAgent.ID().String(),
			AgentID:    conversationAgent.AgentID().String(),
			CreateTime: conversationAgent.CreateTime(),
		},
	}, nil
}
