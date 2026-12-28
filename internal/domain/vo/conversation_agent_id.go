package vo

import (
	"errors"

	"github.com/google/uuid"
)

type ConversationAgentID struct {
	value string
}

var (
	ErrConversationAgentIDInvalid = errors.New("invalid conversation agent ID")
)

func NewConversationAgentID(value string) (ConversationAgentID, error) {
	id, err := uuid.Parse(value)
	if err != nil {
		return ConversationAgentID{}, ErrConversationAgentIDInvalid
	}

	return ConversationAgentID{value: id.String()}, nil
}

func GenerateConversationAgentID() ConversationAgentID {
	return ConversationAgentID{
		value: uuid.Must(uuid.NewV7()).String(),
	}
}

func (id ConversationAgentID) String() string {
	return id.value
}

func (id ConversationAgentID) Equal(other ConversationAgentID) bool {
	return id.value == other.value
}
