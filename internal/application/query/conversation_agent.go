package query

import (
	"context"

	"github.com/velonyapp/conversation/internal/application/common"
	"github.com/velonyapp/conversation/internal/domain/vo"
)

type ConversationAgentScope struct {
	ConversationID vo.ConversationID
	UserID         vo.UserID
}

type ConversationAgent interface {
	Find(ctx context.Context, conversationAgentID vo.ConversationAgentID, scope ConversationAgentScope) (*common.ConversationAgentResult, error)
	BatchFind(ctx context.Context, conversationAgentIDs []vo.ConversationAgentID, scope ConversationAgentScope) (map[vo.ConversationAgentID]common.ConversationAgentResult, error)
	BatchFindByAgent(ctx context.Context, agentIDs []vo.AgentID, scope ConversationAgentScope) (map[vo.AgentID]common.ConversationAgentResult, error)
	List(ctx context.Context, scope ConversationAgentScope, pageSize int32, pageToken string) ([]common.ConversationAgentResult, string, error)
}
