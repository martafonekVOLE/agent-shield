package agents

import "agent-shield/internal/agent-shield/resolver"

type Agent interface {
	Install(binPath string) error
	Parse(raw []byte) (ToolCall, error)
	Encode(decision resolver.Decision) ([]byte, error)
}
