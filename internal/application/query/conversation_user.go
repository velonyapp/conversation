package query

import (
	"context"

	"github.com/velonyapp/conversation/internal/application/common"
	"github.com/velonyapp/conversation/internal/domain/vo"
)

const conversationUserAliasMe = "me"

type ConversationUserScope struct {
	ConversationID vo.ConversationID
	UserID         vo.UserID
}

type ConversationUser interface {
	Find(ctx context.Context, conversationUserID vo.ConversationUserID, scope ConversationUserScope) (*common.ConversationUserResult, error)
	FindMe(ctx context.Context, scope ConversationUserScope) (*common.ConversationUserResult, error)
	BatchFind(ctx context.Context, conversationUserIDs []vo.ConversationUserID, scope ConversationUserScope) (map[vo.ConversationUserID]common.ConversationUserResult, error)
	BatchFindByUser(ctx context.Context, userIDs []vo.UserID, scope ConversationUserScope) (map[vo.UserID]common.ConversationUserResult, error)
	List(ctx context.Context, scope ConversationUserScope, pageSize int32, pageToken string) ([]common.ConversationUserResult, string, error)
}
