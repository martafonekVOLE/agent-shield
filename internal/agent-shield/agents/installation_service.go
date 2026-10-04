package agents

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const (
	hookTimeoutSeconds     = 5
	hookTypeCommand        = "command"
	hooksKey               = "hooks"
	matcherKey             = "matcher"
	eventPreToolUse        = "PreToolUse"
	permissionDecisionDeny = "deny"
)

var (
	ErrResolvingBinaryPath = errors.New("resolving agent-shield binary path failed")
	ErrInstallingAgentHook = errors.New("installing agent hook failed")
)

type hookCommand struct {
	Type    string `json:"type"`
	Command string `json:"command"`
	Timeout int    `json:"timeout"`
}

type hookEntry struct {
	Matcher string        `json:"matcher"`
	Hooks   []hookCommand `json:"hooks"`
}

func Install(agents []Agent) error {
	binPath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("%w: %w", ErrResolvingBinaryPath, err)
	}

	binPath, err = filepath.EvalSymlinks(binPath)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrResolvingBinaryPath, err)
	}

	for _, t := range agents {
		err = t.Install(binPath)
		if err != nil {
			return fmt.Errorf("%w: %w", ErrInstallingAgentHook, err)
		}
	}
	return nil
}

func installInto(path string, merge func(doc map[string]any) error) error {
	doc := map[string]any{}

	data, err := os.ReadFile(path)
	switch {
	case err == nil:
		err = json.Unmarshal(data, &doc)
		if err != nil {
			return fmt.Errorf("parsing %s: %w", path, err)
		}
	case os.IsNotExist(err):
	default:
		return fmt.Errorf("reading %s: %w", path, err)
	}

	err = merge(doc)
	if err != nil {
		return err
	}

	err = os.MkdirAll(filepath.Dir(path), 0o755)
	if err != nil {
		return fmt.Errorf("creating %s: %w", filepath.Dir(path), err)
	}

	out, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return fmt.Errorf("encoding %s: %w", path, err)
	}
	return os.WriteFile(path, out, 0o644)
}

func mergeHookEntry(doc map[string]any, event, matcher, command string, timeoutSeconds int) error {
	entryJSON, err := json.Marshal(hookEntry{
		Matcher: matcher,
		Hooks:   []hookCommand{{Type: hookTypeCommand, Command: command, Timeout: timeoutSeconds}},
	})
	if err != nil {
		return err
	}

	var entry any
	err = json.Unmarshal(entryJSON, &entry)
	if err != nil {
		return err
	}

	hooks, _ := doc[hooksKey].(map[string]any)
	if hooks == nil {
		hooks = map[string]any{}
	}

	entries, _ := hooks[event].([]any)

	replaced := false
	for i, raw := range entries {
		m, ok := raw.(map[string]any)
		if ok && m[matcherKey] == matcher {
			entries[i] = entry
			replaced = true
			break
		}
	}
	if !replaced {
		entries = append(entries, entry)
	}

	hooks[event] = entries
	doc[hooksKey] = hooks
	return nil
}
