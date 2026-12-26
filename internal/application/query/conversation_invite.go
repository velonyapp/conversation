package query

import (
	"context"
	"time"

	"github.com/velonyapp/conversation/internal/application/common"
	"github.com/velonyapp/conversation/internal/domain/vo"
)

type ConversationInviteScope struct {
	ConversationID vo.ConversationID
	UserID         vo.UserID
}

type ConversationInviteFilter struct {
	Active *bool
}

type ConversationInvitePreview struct {
	Title       string
	Description string
	UserCount   int32
	UseCount    int32
	MaxUseCount *int32
	ExpireTime  *time.Time
}

type ConversationInvite interface {
	List(ctx context.Context, scope ConversationInviteScope, filter ConversationInviteFilter, now time.Time, pageSize int32, pageToken string) ([]common.ConversationInviteResult, string, error)
	FindPreview(ctx context.Context, conversationID vo.ConversationID, code vo.ConversationInviteCode) (*ConversationInvitePreview, error)
}
