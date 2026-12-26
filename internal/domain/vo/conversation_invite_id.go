package vo

import (
	"errors"

	"github.com/google/uuid"
)

type ConversationInviteID struct {
	value string
}

var (
	ErrConversationInviteIDInvalid = errors.New("invalid conversation invite ID")
)

func NewConversationInviteID(value string) (ConversationInviteID, error) {
	id, err := uuid.Parse(value)
	if err != nil {
		return ConversationInviteID{}, ErrConversationInviteIDInvalid
	}

	return ConversationInviteID{value: id.String()}, nil
}

func GenerateConversationInviteID() ConversationInviteID {
	return ConversationInviteID{
		value: uuid.Must(uuid.NewV7()).String(),
	}
}

func (id ConversationInviteID) String() string {
	return id.value
}

func (id ConversationInviteID) Equal(other ConversationInviteID) bool {
	return id.value == other.value
}
