package vo

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
)

const (
	conversationInviteCodeByteLength = 12
	conversationInviteCodeCharLength = 16
)

var (
	ErrConversationInviteCodeInvalid = errors.New("invalid conversation invite code")
)

type ConversationInviteCode struct {
	value string
}

func NewConversationInviteCode(value string) (ConversationInviteCode, error) {
	if len(value) != conversationInviteCodeCharLength {
		return ConversationInviteCode{}, ErrConversationInviteCodeInvalid
	}

	raw, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil || len(raw) != conversationInviteCodeByteLength {
		return ConversationInviteCode{}, ErrConversationInviteCodeInvalid
	}

	if base64.RawURLEncoding.EncodeToString(raw) != value {
		return ConversationInviteCode{}, ErrConversationInviteCodeInvalid
	}

	return ConversationInviteCode{value: value}, nil
}

func GenerateConversationInviteCode() (ConversationInviteCode, error) {
	raw := make([]byte, conversationInviteCodeByteLength)
	if _, err := rand.Read(raw); err != nil {
		return ConversationInviteCode{}, err
	}

	return ConversationInviteCode{
		value: base64.RawURLEncoding.EncodeToString(raw),
	}, nil
}

func (c ConversationInviteCode) String() string {
	return c.value
}

func (c ConversationInviteCode) Equal(other ConversationInviteCode) bool {
	return c.value == other.value
}
