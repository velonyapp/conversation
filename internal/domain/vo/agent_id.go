package vo

import (
	"errors"
)

type AgentID struct {
	value string
}

var (
	ErrAgentIDInvalid = errors.New("invalid agent ID")
)

func NewAgentID(value string) AgentID {
	return AgentID{value: value}
}

func (id AgentID) String() string {
	return id.value
}

func (id AgentID) Equal(other AgentID) bool {
	return id.value == other.value
}
