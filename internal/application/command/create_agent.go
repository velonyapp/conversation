package command

import (
	"context"

	"github.com/velonyapp/conversation/internal/domain/entity"
	"github.com/velonyapp/conversation/internal/domain/repo"
	"github.com/velonyapp/conversation/internal/domain/vo"
)

type CreateAgent struct {
	AgentID string
}

type CreateAgentResult struct {
}

func (CreateAgent) resultType() CreateAgentResult {
	return CreateAgentResult{}
}

type CreateAgentHandler Handler[CreateAgent, CreateAgentResult]

type createAgentHandler struct {
	agentRepo repo.Agent
}

func NewCreateAgentHandler(
	agentRepo repo.Agent,
) CreateAgentHandler {
	return &createAgentHandler{
		agentRepo: agentRepo,
	}
}

func (h *createAgentHandler) Handle(
	ctx context.Context,
	cmd CreateAgent,
) (CreateAgentResult, error) {
	agentID := vo.NewAgentID(cmd.AgentID)

	agent := entity.NewAgent(agentID)

	if err := h.agentRepo.Save(ctx, agent); err != nil {
		return CreateAgentResult{}, err
	}

	return CreateAgentResult{}, nil
}
