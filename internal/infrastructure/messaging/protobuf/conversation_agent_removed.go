package protobuf

import (
	v1 "github.com/velonyapp/conversation/gen/event/v1"
	"github.com/velonyapp/conversation/internal/application/integrationevent"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func conversationAgentRemovedPayload(event integrationevent.ConversationAgentRemoved) *v1.ConversationAgentRemovedPayload {
	return &v1.ConversationAgentRemovedPayload{
		ConversationAgentId: event.AggregateID(),
		ConversationId:      event.ConversationID(),
		AgentId:             event.AgentID(),
		RemoveTime:          timestamppb.New(event.OccurTime()),
	}
}
