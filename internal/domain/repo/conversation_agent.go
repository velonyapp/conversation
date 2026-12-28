package repo

import (
	"context"
	"errors"

	"github.com/velonyapp/conversation/internal/domain/entity"
	"github.com/velonyapp/conversation/internal/domain/vo"
)

var (
	ErrConversationAgentAlreadyExists = errors.New("conversation agent already exists")
)

type ConversationAgent interface {
	FindByID(ctx context.Context, conversationAgentID vo.ConversationAgentID) (*entity.ConversationAgent, error)
	FindByConversationIDAndAgentID(ctx context.Context, conversationID vo.ConversationID, agentID vo.AgentID) (*entity.ConversationAgent, error)

	Save(ctx context.Context, conversationAgent *entity.ConversationAgent) error
}
