package protobuf

import (
	v1 "github.com/velonyapp/conversation/gen/event/v1"
	"github.com/velonyapp/conversation/internal/application/integrationevent"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func messageEditedPayload(event integrationevent.MessageEdited) *v1.MessageEditedPayload {
	payload := &v1.MessageEditedPayload{
		MessageId:      event.AggregateID(),
		ConversationId: event.ConversationID(),
		AuthorType:     event.AuthorType(),
		Content:        event.Content(),
		EditTime:       timestamppb.New(event.OccurTime()),
		Version:        event.Version(),
	}
	if userID := event.UserID(); userID != nil {
		payload.Author = &v1.MessageEditedPayload_UserId{
			UserId: *userID,
		}
	} else if agentID := event.AgentID(); agentID != nil {
		payload.Author = &v1.MessageEditedPayload_AgentId{
			AgentId: *agentID,
		}
	}

	return payload
}
