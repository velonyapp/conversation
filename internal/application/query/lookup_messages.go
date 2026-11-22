package query

import (
	"context"

	"github.com/velonyapp/conversation/internal/application/common"
	"github.com/velonyapp/conversation/internal/domain/vo"
)

type LookupMessages struct {
	ActorID string

	ConversationID string
	Messages       []LookupMessage
}

type LookupMessage struct {
	ConversationID string
	MessageID      string
}

type LookupMessagesResult struct {
	Messages map[LookupMessage]common.MessageResult
}

func (LookupMessages) resultType() LookupMessagesResult {
	return LookupMessagesResult{}
}

type LookupMessagesHandler Handler[LookupMessages, LookupMessagesResult]

type lookupMessagesHandler struct {
	messageQuery Message
}

func NewLookupMessagesHandler(
	messageQuery Message,
) LookupMessagesHandler {
	return &lookupMessagesHandler{
		messageQuery: messageQuery,
	}
}

func (h *lookupMessagesHandler) Handle(
	ctx context.Context,
	qry LookupMessages,
) (LookupMessagesResult, error) {
	actorID := vo.NewUserID(qry.ActorID)

	var conversationID *vo.ConversationID
	if qry.ConversationID != "-" {
		value, _ := vo.NewConversationID(qry.ConversationID)
		conversationID = &value
	}

	messageIDs := make([]vo.MessageID, 0, len(qry.Messages))
	latestConversationIDs := make([]vo.ConversationID, 0, len(qry.Messages))
	for _, message := range qry.Messages {
		if message.MessageID == messageAliasLatest {
			conversationID, _ := vo.NewConversationID(message.ConversationID)
			latestConversationIDs = append(latestConversationIDs, conversationID)
		} else {
			messageID, _ := vo.NewMessageID(message.MessageID)
			messageIDs = append(messageIDs, messageID)
		}
	}

	scope := MessageBatchScope{
		ConversationID: conversationID,
		UserID:         actorID,
	}

	messages, err := h.messageQuery.BatchFind(ctx, messageIDs, scope)
	if err != nil {
		return LookupMessagesResult{}, err
	}
	latestMessages, err := h.messageQuery.BatchFindLatest(ctx, latestConversationIDs, scope)
	if err != nil {
		return LookupMessagesResult{}, err
	}

	messageResults := make(map[LookupMessage]common.MessageResult, len(qry.Messages))
	for _, requestedMessage := range qry.Messages {
		var (
			message common.MessageResult
			ok      bool
		)
		if requestedMessage.MessageID == messageAliasLatest {
			conversationID, _ := vo.NewConversationID(requestedMessage.ConversationID)
			message, ok = latestMessages[conversationID]
		} else {
			messageID, _ := vo.NewMessageID(requestedMessage.MessageID)
			message, ok = messages[messageID]
		}
		if !ok {
			continue
		}

		messageResults[requestedMessage] = message
	}

	return LookupMessagesResult{
		Messages: messageResults,
	}, nil
}
