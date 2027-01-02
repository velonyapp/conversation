package vo

import "errors"

var (
	ErrMessageAuthorTypeInvalid = errors.New("invalid message author type")
)

type MessageAuthorType string

const (
	MessageAuthorTypeUser  MessageAuthorType = "USER"
	MessageAuthorTypeAgent MessageAuthorType = "AGENT"
)

func NewMessageAuthorType(value string) (MessageAuthorType, error) {
	authorType := MessageAuthorType(value)

	switch authorType {
	case MessageAuthorTypeUser,
		MessageAuthorTypeAgent:
		return authorType, nil
	default:
		return "", ErrMessageAuthorTypeInvalid
	}
}

func (t MessageAuthorType) String() string {
	return string(t)
}

func (t MessageAuthorType) Equal(other MessageAuthorType) bool {
	return t == other
}

func (t MessageAuthorType) IsUser() bool {
	return t == MessageAuthorTypeUser
}

func (t MessageAuthorType) IsAgent() bool {
	return t == MessageAuthorTypeAgent
}
