package protobuf

import (
	v1 "github.com/velonyapp/conversation/gen/event/v1"
	"github.com/velonyapp/conversation/internal/application/integrationevent"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func conversationAgentAddedPayload(event integrationevent.ConversationAgentAdded) *v1.ConversationAgentAddedPayload {
	return &v1.ConversationAgentAddedPayload{
		ConversationAgentId: event.AggregateID(),
		ConversationId:      event.ConversationID(),
		AgentId:             event.AgentID(),
		AddTime:             timestamppb.New(event.OccurTime()),
	}
}
