package agents

import (
	"agent-shield/internal/agent-shield/policy"
	"encoding/json"
	"net"
	"time"
)

const (
	EnvSocketPath     = "AGENT_SHIELD_SOCK"
	socketDialTimeout = 300 * time.Millisecond
)

func DecideViaSocket(sockPath string, t policy.Target) (policy.Decision, bool) {
	if sockPath == "" {
		return policy.Decision{}, false
	}

	conn, err := net.DialTimeout("unix", sockPath, socketDialTimeout)
	if err != nil {
		return policy.Decision{}, false
	}
	defer conn.Close()

	_ = conn.SetDeadline(time.Now().Add(socketDialTimeout))

	if err := json.NewEncoder(conn).Encode(t); err != nil {
		return policy.Decision{}, false
	}

	var d policy.Decision
	if err := json.NewDecoder(conn).Decode(&d); err != nil {
		return policy.Decision{}, false
	}
	return d, true
}
