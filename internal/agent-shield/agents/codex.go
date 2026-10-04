package agents

import (
	"agent-shield/internal/agent-shield/resolver"
	"encoding/json"
	"os"
	"path/filepath"
)

const (
	codexConfigDir   = ".codex"
	codexHooksFile   = "hooks.json"
	codexToolMatcher = "mcp__.*"
)

type Codex struct{}

type codexPayload struct {
	ToolName  string          `json:"tool_name"`
	ToolInput json.RawMessage `json:"tool_input"`
}

type codexToolInput struct {
	URL string `json:"url"`
}

type codexOutput struct {
	HookSpecificOutput struct {
		HookEventName            string `json:"hookEventName"`
		PermissionDecision       string `json:"permissionDecision"`
		PermissionDecisionReason string `json:"permissionDecisionReason,omitempty"`
	} `json:"hookSpecificOutput"`
}

func (Codex) Parse(raw []byte) (ToolCall, error) {
	var payload codexPayload
	err := json.Unmarshal(raw, &payload)
	if err != nil {
		return ToolCall{}, err
	}

	var in codexToolInput
	_ = json.Unmarshal(payload.ToolInput, &in)
	return ToolCall{URL: in.URL}, nil
}

func (Codex) Install(binPath string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	path := filepath.Join(home, codexConfigDir, codexHooksFile)

	return installInto(path, func(doc map[string]any) error {
		return mergeHookEntry(doc, eventPreToolUse, codexToolMatcher, binPath+" "+SubcommandCodexHook, hookTimeoutSeconds)
	})
}

func (Codex) Encode(decision resolver.Decision) ([]byte, error) {
	if decision.Action != resolver.Block {
		return nil, nil
	}
	var out codexOutput
	out.HookSpecificOutput.HookEventName = eventPreToolUse
	out.HookSpecificOutput.PermissionDecision = permissionDecisionDeny
	out.HookSpecificOutput.PermissionDecisionReason = decision.Message()
	return json.Marshal(out)
}
