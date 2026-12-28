package command

import (
	"context"

	"github.com/velonyapp/conversation/internal/domain/repo"
	"github.com/velonyapp/conversation/internal/domain/vo"
)

type DeleteAgent struct {
	AgentID string
}

type DeleteAgentResult struct {
}

func (DeleteAgent) resultType() DeleteAgentResult {
	return DeleteAgentResult{}
}

type DeleteAgentHandler Handler[DeleteAgent, DeleteAgentResult]

type deleteAgentHandler struct {
	agentRepo repo.Agent
}

func NewDeleteAgentHandler(
	agentRepo repo.Agent,
) DeleteAgentHandler {
	return &deleteAgentHandler{
		agentRepo: agentRepo,
	}
}

func (h *deleteAgentHandler) Handle(
	ctx context.Context,
	cmd DeleteAgent,
) (DeleteAgentResult, error) {
	agentID := vo.NewAgentID(cmd.AgentID)

	if err := h.agentRepo.Delete(ctx, agentID); err != nil {
		return DeleteAgentResult{}, err
	}

	return DeleteAgentResult{}, nil
}
