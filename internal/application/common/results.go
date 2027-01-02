package common

import "time"

type ConversationResult struct {
	ID          string
	Title       string
	Description string
	CreateTime  time.Time
	UpdateTime  time.Time
}

type ConversationUserResult struct {
	ID         string
	UserID     string
	Role       string
	CreateTime time.Time
	UpdateTime time.Time
}

type ConversationAgentResult struct {
	ID         string
	AgentID    string
	CreateTime time.Time
}

type ConversationInviteResult struct {
	ID             string
	ConversationID string
	UserID         *string
	Code           string
	UseCount       int32
	MaxUseCount    *int32
	ExpireTime     *time.Time
	Active         bool
	CreateTime     time.Time
	UpdateTime     time.Time
}

type ConversationPreviewResult struct {
	Title       string
	Description string
	UserCount   int32
}

type MessageResult struct {
	ID             string
	ConversationID string
	AuthorType     string
	UserID         *string
	AgentID        *string
	Content        string
	CreateTime     time.Time
	UpdateTime     time.Time
}
