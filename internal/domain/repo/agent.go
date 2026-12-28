package repo

import (
	"context"

	"github.com/velonyapp/conversation/internal/domain/entity"
	"github.com/velonyapp/conversation/internal/domain/vo"
)

type Agent interface {
	FindByID(ctx context.Context, agentID vo.AgentID) (*entity.Agent, error)

	Save(ctx context.Context, agent *entity.Agent) error
	Delete(ctx context.Context, agentID vo.AgentID) error
}
