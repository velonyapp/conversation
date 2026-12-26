package common

import "errors"

var (
	ErrConversationNotFound       = errors.New("conversation not found")
	ErrUserNotFound               = errors.New("user not found")
	ErrConversationUserNotFound   = errors.New("conversation user not found")
	ErrConversationInviteNotFound = errors.New("conversation invite not found")
	ErrMessageNotFound            = errors.New("message not found")
)
