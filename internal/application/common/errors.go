package common

import "errors"

var (
	ErrVersionConflict                      = errors.New("version conflict")
	ErrForbidden                            = errors.New("forbidden")
	ErrConversationNotFound                 = errors.New("conversation not found")
	ErrUserNotFound                         = errors.New("user not found")
	ErrAgentNotFound                        = errors.New("agent not found")
	ErrConversationUserNotFound             = errors.New("conversation user not found")
	ErrConversationAgentNotFound            = errors.New("conversation agent not found")
	ErrConversationInviteNotFound           = errors.New("conversation invite not found")
	ErrMessageNotFound                      = errors.New("message not found")
	ErrInvalidPageToken                     = errors.New("invalid page token")
	ErrInvalidConversationTitle             = errors.New("invalid conversation title")
	ErrInvalidConversationDescription       = errors.New("invalid conversation description")
	ErrConversationUserAlreadyExists        = errors.New("conversation user already exists")
	ErrConversationAgentAlreadyExists       = errors.New("conversation agent already exists")
	ErrCannotActOnSelf                      = errors.New("cannot perform this action on yourself")
	ErrCannotLeaveConversation              = errors.New("cannot leave conversation")
	ErrConversationInviteCodeConflict       = errors.New("conversation invite code conflict")
	ErrConversationInviteExpired            = errors.New("conversation invite is expired")
	ErrConversationInviteExhausted          = errors.New("conversation invite has reached its maximum uses")
	ErrInvalidConversationInviteMaxUseCount = errors.New("invalid conversation invite max use count")
	ErrInvalidConversationInviteTTL         = errors.New("invalid conversation invite ttl")
	ErrInvalidMessageID                     = errors.New("invalid message ID")
	ErrInvalidMessageContent                = errors.New("invalid message content")
)
