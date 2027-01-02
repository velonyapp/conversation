package protobuf

import (
	v1 "github.com/velonyapp/conversation/gen/event/v1"
	"github.com/velonyapp/conversation/internal/application/integrationevent"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func messageDeletedPayload(event integrationevent.MessageDeleted) *v1.MessageDeletedPayload {
	payload := &v1.MessageDeletedPayload{
		MessageId:      event.AggregateID(),
		ConversationId: event.ConversationID(),
		AuthorType:     event.AuthorType(),
		DeleteTime:     timestamppb.New(event.OccurTime()),
	}
	if userID := event.UserID(); userID != nil {
		payload.Author = &v1.MessageDeletedPayload_UserId{
			UserId: *userID,
		}
	} else if agentID := event.AgentID(); agentID != nil {
		payload.Author = &v1.MessageDeletedPayload_AgentId{
			AgentId: *agentID,
		}
	}

	return payload
}
