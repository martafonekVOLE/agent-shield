package agents

import (
	"agent-shield/internal/agent-shield/resolver"
	"encoding/json"
	"os"
	"path/filepath"
)

const (
	claudeCodeSettingsDir  = ".claude"
	claudeCodeSettingsFile = "settings.json"
	claudeCodeToolMatcher  = "mcp__claude-in-chrome__navigate|mcp__claude-in-chrome__tabs_create_mcp|WebFetch"
	eventSessionStart      = "SessionStart"
	sessionStartMatcher    = "startup|resume"
)

type Claude struct{}

type claudePayload struct {
	ToolName  string          `json:"tool_name"`
	ToolInput json.RawMessage `json:"tool_input"`
}

type claudeToolInput struct {
	URL string `json:"url"`
}

type claudeOutput struct {
	HookSpecificOutput struct {
		HookEventName            string `json:"hookEventName"`
		PermissionDecision       string `json:"permissionDecision"`
		PermissionDecisionReason string `json:"permissionDecisionReason,omitempty"`
	} `json:"hookSpecificOutput"`
}

func (Claude) Parse(raw []byte) (ToolCall, error) {
	var payload claudePayload
	err := json.Unmarshal(raw, &payload)
	if err != nil {
		return ToolCall{}, err
	}

	var in claudeToolInput
	_ = json.Unmarshal(payload.ToolInput, &in)
	return ToolCall{URL: in.URL}, nil
}

func (Claude) Install(binPath string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	path := filepath.Join(home, claudeCodeSettingsDir, claudeCodeSettingsFile)
	return installInto(path, func(doc map[string]any) error {
		err := mergeHookEntry(doc, eventPreToolUse, claudeCodeToolMatcher, binPath+" "+SubcommandClaudeHook, hookTimeoutSeconds)
		if err != nil {
			return err
		}
		return mergeHookEntry(doc, eventSessionStart, sessionStartMatcher, binPath+" "+SubcommandSessionStart, hookTimeoutSeconds)
	})
}

func (Claude) Encode(decision resolver.Decision) ([]byte, error) {
	if decision.Action != resolver.Block {
		return nil, nil
	}
	var out claudeOutput
	out.HookSpecificOutput.HookEventName = eventPreToolUse
	out.HookSpecificOutput.PermissionDecision = permissionDecisionDeny
	out.HookSpecificOutput.PermissionDecisionReason = decision.Message()
	return json.Marshal(out)
}
