package entity

import (
	"errors"
	"time"

	"github.com/velonyapp/conversation/internal/domain/vo"
)

var (
	ErrConversationInviteDeleted            = errors.New("conversation invite is deleted")
	ErrConversationInviteExpired            = errors.New("conversation invite is expired")
	ErrConversationInviteExhausted          = errors.New("conversation invite has reached its maximum uses")
	ErrConversationInviteMaxUseCountInvalid = errors.New("conversation invite max use count must be positive")
	ErrConversationInviteExpireTimeInvalid  = errors.New("conversation invite expire time must be in the future")
)

type ConversationInvite struct {
	id             vo.ConversationInviteID
	conversationID vo.ConversationID
	userID         *vo.UserID
	code           vo.ConversationInviteCode
	useCount       int32
	maxUseCount    *int32
	expireTime     *time.Time
	createTime     time.Time
	updateTime     time.Time
	deleteTime     *time.Time

	version uint32
	isNew   bool
	isDirty bool
}

func NewConversationInvite(
	conversationID vo.ConversationID,
	userID vo.UserID,
	code vo.ConversationInviteCode,
	maxUseCount *int32,
	expireTime *time.Time,
	now time.Time,
) (*ConversationInvite, error) {
	if maxUseCount != nil && *maxUseCount <= 0 {
		return nil, ErrConversationInviteMaxUseCountInvalid
	}
	if expireTime != nil && !expireTime.After(now) {
		return nil, ErrConversationInviteExpireTimeInvalid
	}

	var maxUseCountCopy *int32
	if maxUseCount != nil {
		value := *maxUseCount
		maxUseCountCopy = &value
	}

	var expireTimeCopy *time.Time
	if expireTime != nil {
		value := *expireTime
		expireTimeCopy = &value
	}

	userIDCopy := userID

	return &ConversationInvite{
		id:             vo.GenerateConversationInviteID(),
		conversationID: conversationID,
		userID:         &userIDCopy,
		code:           code,
		useCount:       0,
		maxUseCount:    maxUseCountCopy,
		expireTime:     expireTimeCopy,
		createTime:     now,
		updateTime:     now,

		version: 0,
		isNew:   true,
		isDirty: true,
	}, nil
}

func ReconstituteConversationInvite(
	id vo.ConversationInviteID,
	conversationID vo.ConversationID,
	userID *vo.UserID,
	code vo.ConversationInviteCode,
	useCount int32,
	maxUseCount *int32,
	expireTime *time.Time,
	createTime time.Time,
	updateTime time.Time,
	deleteTime *time.Time,
	version uint32,
) *ConversationInvite {
	c := &ConversationInvite{
		id:             id,
		conversationID: conversationID,
		code:           code,
		useCount:       useCount,
		createTime:     createTime,
		updateTime:     updateTime,
		version:        version,
	}
	if userID != nil {
		value := *userID
		c.userID = &value
	}
	if maxUseCount != nil {
		value := *maxUseCount
		c.maxUseCount = &value
	}
	if expireTime != nil {
		value := *expireTime
		c.expireTime = &value
	}
	if deleteTime != nil {
		value := *deleteTime
		c.deleteTime = &value
	}

	return c
}

func (c *ConversationInvite) ID() vo.ConversationInviteID {
	return c.id
}

func (c *ConversationInvite) ConversationID() vo.ConversationID {
	return c.conversationID
}

func (c *ConversationInvite) HasUser() bool {
	return c.userID != nil
}

func (c *ConversationInvite) UserID() *vo.UserID {
	if c.userID == nil {
		return nil
	}

	value := *c.userID
	return &value
}

func (c *ConversationInvite) Code() vo.ConversationInviteCode {
	return c.code
}

func (c *ConversationInvite) UseCount() int32 {
	return c.useCount
}

func (c *ConversationInvite) MaxUseCount() *int32 {
	if c.maxUseCount == nil {
		return nil
	}

	value := *c.maxUseCount
	return &value
}

func (c *ConversationInvite) HasExpireTime() bool {
	return c.expireTime != nil
}

func (c *ConversationInvite) ExpireTime() *time.Time {
	if !c.HasExpireTime() {
		return nil
	}

	value := *c.expireTime
	return &value
}

func (c *ConversationInvite) CreateTime() time.Time {
	return c.createTime
}

func (c *ConversationInvite) UpdateTime() time.Time {
	return c.updateTime
}

func (c *ConversationInvite) DeleteTime() *time.Time {
	if c.deleteTime == nil {
		return nil
	}

	value := *c.deleteTime
	return &value
}

func (c *ConversationInvite) IsDeleted() bool {
	return c.deleteTime != nil
}

func (c *ConversationInvite) IsExpired(now time.Time) bool {
	return c.HasExpireTime() && !c.expireTime.After(now)
}

func (c *ConversationInvite) IsExhausted() bool {
	return c.maxUseCount != nil && c.useCount >= *c.maxUseCount
}

func (c *ConversationInvite) Use(now time.Time) error {
	if c.IsDeleted() {
		return ErrConversationInviteDeleted
	}
	if c.IsExpired(now) {
		return ErrConversationInviteExpired
	}
	if c.IsExhausted() {
		return ErrConversationInviteExhausted
	}

	c.useCount++
	c.updateTime = now

	c.markDirty()

	return nil
}

func (c *ConversationInvite) Delete(now time.Time) error {
	if c.IsDeleted() {
		return nil
	}

	c.deleteTime = &now
	c.updateTime = now

	c.markDirty()

	return nil
}

func (c *ConversationInvite) Version() uint32 {
	return c.version
}

func (c *ConversationInvite) IsNew() bool {
	return c.isNew
}

func (c *ConversationInvite) IsDirty() bool {
	return c.isDirty
}

func (c *ConversationInvite) markDirty() {
	if c.isDirty {
		return
	}

	c.isDirty = true
	c.version++
}

func (c *ConversationInvite) MarkPersisted() {
	c.isNew = false
	c.isDirty = false
}
