package repo

import (
	"context"
	"errors"

	"github.com/velonyapp/conversation/internal/domain/entity"
	"github.com/velonyapp/conversation/internal/domain/vo"
)

var (
	ErrConversationInviteCodeConflict    = errors.New("conversation invite code conflict")
	ErrConversationInviteVersionConflict = errors.New("conversation invite version conflict")
)

type ConversationInvite interface {
	FindByID(ctx context.Context, conversationInviteID vo.ConversationInviteID) (*entity.ConversationInvite, error)
	FindByConversationIDAndCode(ctx context.Context, conversationID vo.ConversationID, code vo.ConversationInviteCode) (*entity.ConversationInvite, error)

	Save(ctx context.Context, conversationInvite *entity.ConversationInvite) error
}
