package agents

import (
	"agent-shield/internal/agent-shield/policy"
)

type Agent interface {
	Install(binPath string) error
	Parse(raw []byte) (ToolCall, error)
	Encode(decision policy.Decision) ([]byte, error)
}
