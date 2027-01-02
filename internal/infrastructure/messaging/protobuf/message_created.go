package protobuf

import (
	v1 "github.com/velonyapp/conversation/gen/event/v1"
	"github.com/velonyapp/conversation/internal/application/integrationevent"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func messageCreatedPayload(event integrationevent.MessageCreated) *v1.MessageCreatedPayload {
	payload := &v1.MessageCreatedPayload{
		MessageId:      event.AggregateID(),
		ConversationId: event.ConversationID(),
		AuthorType:     event.AuthorType(),
		Content:        event.Content(),
		CreateTime:     timestamppb.New(event.OccurTime()),
		Version:        event.Version(),
	}
	if userID := event.UserID(); userID != nil {
		payload.Author = &v1.MessageCreatedPayload_UserId{
			UserId: *userID,
		}
	} else if agentID := event.AgentID(); agentID != nil {
		payload.Author = &v1.MessageCreatedPayload_AgentId{
			AgentId: *agentID,
		}
	}

	return payload
}
