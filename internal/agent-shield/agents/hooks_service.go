package agents

import (
	"agent-shield/internal/agent-shield/policy"
	thirdparty "agent-shield/internal/agent-shield/third-party"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
)

const (
	SubcommandClaudeHook   = "claude-hook"
	SubcommandCodexHook    = "codex-hook"
	SubcommandSessionStart = "session-start"
)

var (
	ErrHookInput          = errors.New("reading hook input failed")
	ErrHookParsing        = errors.New("parsing hook input failed")
	ErrHookOutputEncoding = errors.New("encoding hook output failed")
)

type ToolCall struct {
	URL string
}

func HandlePreToolUseHook(agent Agent, r io.Reader, w io.Writer) error {
	raw, err := io.ReadAll(r)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrHookInput, err)
	}

	call, err := agent.Parse(raw)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrHookParsing, err)
	}

	decision := policy.Decision{Action: policy.Allow}
	if call.URL != "" {
		target, err := url.Parse(call.URL)
		if err == nil && target.Hostname() != "" {
			decision = decide(policy.Target{Host: target.Hostname(), URL: call.URL})
		}
	}

	out, err := agent.Encode(decision)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrHookOutputEncoding, err)
	}
	if len(out) == 0 {
		return nil
	}

	_, err = w.Write(out)
	return err
}

func decide(t policy.Target) policy.Decision {
	sockPath := os.Getenv(EnvSocketPath)
	if sockPath == "" {
		return policy.Decision{Action: policy.Allow}
	}

	if d, ok := DecideViaSocket(sockPath, t); ok {
		return d
	}

	provider, err := thirdparty.FromEnv()
	if err != nil {
		return policy.Decision{Action: policy.Allow}
	}

	return policy.NewDecisionMaker(provider).Decide(t)
}
