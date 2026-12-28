package entity

import (
	"github.com/velonyapp/conversation/internal/domain/vo"
)

type Agent struct {
	id vo.AgentID
}

func NewAgent(
	id vo.AgentID,
) *Agent {
	return &Agent{
		id: id,
	}
}

func ReconstituteAgent(
	id vo.AgentID,
) *Agent {
	return &Agent{
		id: id,
	}
}

func (a *Agent) ID() vo.AgentID {
	return a.id
}
