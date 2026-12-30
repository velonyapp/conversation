package query

import (
	"context"

	"github.com/velonyapp/conversation/internal/application/common"
	"github.com/velonyapp/conversation/internal/domain/vo"
)

type LookupConversationUsers struct {
	ActorID string

	ConversationID      string
	ConversationUserIDs []string
	UserIDs             []string
}

type LookupConversationUsersResult struct {
	ConversationUsers       map[string]common.ConversationUserResult
	ConversationUsersByUser map[string]common.ConversationUserResult
}

func (LookupConversationUsers) resultType() LookupConversationUsersResult {
	return LookupConversationUsersResult{}
}

type LookupConversationUsersHandler Handler[LookupConversationUsers, LookupConversationUsersResult]

type lookupConversationUsersHandler struct {
	conversationUserQuery ConversationUser
}

func NewLookupConversationUsersHandler(
	conversationUserQuery ConversationUser,
) LookupConversationUsersHandler {
	return &lookupConversationUsersHandler{
		conversationUserQuery: conversationUserQuery,
	}
}

func (h *lookupConversationUsersHandler) Handle(
	ctx context.Context,
	qry LookupConversationUsers,
) (LookupConversationUsersResult, error) {
	actorID := vo.NewUserID(qry.ActorID)

	conversationID, _ := vo.NewConversationID(qry.ConversationID)
	conversationUserIDs := make([]vo.ConversationUserID, 0, len(qry.ConversationUserIDs))
	hasMe := false
	for _, conversationUserID := range qry.ConversationUserIDs {
		if conversationUserID == conversationUserAliasMe {
			hasMe = true
		} else {
			id, _ := vo.NewConversationUserID(conversationUserID)
			conversationUserIDs = append(conversationUserIDs, id)
		}
	}

	userIDs := make([]vo.UserID, len(qry.UserIDs))
	for i, userID := range qry.UserIDs {
		userIDs[i] = vo.NewUserID(userID)
	}

	scope := ConversationUserScope{
		ConversationID: conversationID,
		UserID:         actorID,
	}

	conversationUsers, err := h.conversationUserQuery.BatchFind(ctx, conversationUserIDs, scope)
	if err != nil {
		return LookupConversationUsersResult{}, err
	}

	conversationUsersByUser, err := h.conversationUserQuery.BatchFindByUser(ctx, userIDs, scope)
	if err != nil {
		return LookupConversationUsersResult{}, err
	}

	var me *common.ConversationUserResult
	if hasMe {
		me, err = h.conversationUserQuery.FindMe(ctx, scope)
		if err != nil {
			return LookupConversationUsersResult{}, err
		}
	}

	conversationUserResults := make(map[string]common.ConversationUserResult, len(qry.ConversationUserIDs))
	for _, conversationUserID := range qry.ConversationUserIDs {
		if conversationUserID == conversationUserAliasMe {
			if me != nil {
				conversationUserResults[conversationUserID] = *me
			}
		} else {
			id, _ := vo.NewConversationUserID(conversationUserID)
			conversationUser, ok := conversationUsers[id]
			if !ok {
				continue
			}

			conversationUserResults[conversationUserID] = conversationUser
		}
	}

	conversationUserByUserResults := make(map[string]common.ConversationUserResult, len(conversationUsersByUser))
	for i, userID := range qry.UserIDs {
		conversationUser, ok := conversationUsersByUser[userIDs[i]]
		if !ok {
			continue
		}

		conversationUserByUserResults[userID] = conversationUser
	}

	return LookupConversationUsersResult{
		ConversationUsers:       conversationUserResults,
		ConversationUsersByUser: conversationUserByUserResults,
	}, nil
}
