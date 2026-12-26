package query

import (
	"context"
	"time"

	"github.com/velonyapp/conversation/internal/application/common"
	"github.com/velonyapp/conversation/internal/domain/entity"
	"github.com/velonyapp/conversation/internal/domain/vo"
)

type PreviewConversation struct {
	ConversationID string
	Code           string
}

type PreviewConversationResult struct {
	Preview common.ConversationPreviewResult
}

func (PreviewConversation) resultType() PreviewConversationResult {
	return PreviewConversationResult{}
}

type PreviewConversationHandler Handler[PreviewConversation, PreviewConversationResult]

type previewConversationHandler struct {
	conversationInviteQuery ConversationInvite
}

func NewPreviewConversationHandler(
	conversationInviteQuery ConversationInvite,
) PreviewConversationHandler {
	return &previewConversationHandler{
		conversationInviteQuery: conversationInviteQuery,
	}
}

func (h *previewConversationHandler) Handle(
	ctx context.Context,
	qry PreviewConversation,
) (PreviewConversationResult, error) {
	now := time.Now().UTC()

	conversationID, _ := vo.NewConversationID(qry.ConversationID)
	code, _ := vo.NewConversationInviteCode(qry.Code)

	preview, err := h.conversationInviteQuery.FindPreview(ctx, conversationID, code)
	if err != nil {
		return PreviewConversationResult{}, err
	}
	if preview == nil {
		return PreviewConversationResult{}, common.ErrConversationInviteNotFound
	}
	if preview.ExpireTime != nil && !preview.ExpireTime.After(now) {
		return PreviewConversationResult{}, entity.ErrConversationInviteExpired
	}
	if preview.MaxUseCount != nil && preview.UseCount >= *preview.MaxUseCount {
		return PreviewConversationResult{}, entity.ErrConversationInviteExhausted
	}

	return PreviewConversationResult{
		Preview: common.ConversationPreviewResult{
			Title:       preview.Title,
			Description: preview.Description,
			UserCount:   preview.UserCount,
		},
	}, nil
}
