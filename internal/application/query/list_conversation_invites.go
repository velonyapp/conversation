package query

import (
	"context"
	"time"

	"github.com/velonyapp/conversation/internal/application/common"
	"github.com/velonyapp/conversation/internal/domain/vo"
)

type ListConversationInvites struct {
	ActorID string

	ConversationID string
	Active         *bool
	PageSize       int32
	PageToken      string
}

type ListConversationInvitesResult struct {
	ConversationInvites []common.ConversationInviteResult
	NextPageToken       string
}

func (ListConversationInvites) resultType() ListConversationInvitesResult {
	return ListConversationInvitesResult{}
}

type ListConversationInvitesHandler Handler[ListConversationInvites, ListConversationInvitesResult]

type listConversationInvitesHandler struct {
	conversationInviteQuery ConversationInvite
}

func NewListConversationInvitesHandler(
	conversationInviteQuery ConversationInvite,
) ListConversationInvitesHandler {
	return &listConversationInvitesHandler{
		conversationInviteQuery: conversationInviteQuery,
	}
}

func (h *listConversationInvitesHandler) Handle(
	ctx context.Context,
	qry ListConversationInvites,
) (ListConversationInvitesResult, error) {
	now := time.Now().UTC()

	actorID := vo.NewUserID(qry.ActorID)

	conversationID, _ := vo.NewConversationID(qry.ConversationID)

	invites, nextPageToken, err := h.conversationInviteQuery.List(ctx,
		ConversationInviteScope{
			ConversationID: conversationID,
			UserID:         actorID,
		},
		ConversationInviteFilter{
			Active: qry.Active,
		},
		now,
		qry.PageSize,
		qry.PageToken,
	)
	if err != nil {
		return ListConversationInvitesResult{}, err
	}

	return ListConversationInvitesResult{
		ConversationInvites: invites,
		NextPageToken:       nextPageToken,
	}, nil
}
