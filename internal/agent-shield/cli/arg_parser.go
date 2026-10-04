package cli

import (
	"agent-shield/internal/agent-shield/agents"
	"agent-shield/internal/agent-shield/server"
	"errors"
	"os"
)

type Command func() error

var (
	ErrNotImplemented       = errors.New("not implemented")
	ErrUnknownArgument      = errors.New("unknown argument")
	ErrUnknownInstallTarget = errors.New("unknown install target")
	ErrInvalidInstallUsage  = errors.New("invalid install usage, usage: agent-shield install --claude|--codex [--claude --codex ...]")
)

const (
	CmdRun            = "run"
	CmdLog            = "log"
	CmdInstall        = "install"
	CmdCheck          = "check"
	installFlagClaude = "--claude"
	installFlagCodex  = "--codex"
)

var installTargets = map[string]agents.Agent{
	installFlagClaude: agents.Claude{},
	installFlagCodex:  agents.Codex{},
}

func ArgParse(args []string) Command {
	if len(args) == 0 {
		return func() error {
			printUsage()
			return nil
		}
	}

	cmd := args[0]
	cmdArgs := args[1:]

	switch cmd {
	case CmdRun:
		return func() error { return server.Run(cmdArgs) }
	case CmdLog:
		return func() error { return ErrNotImplemented }
	case CmdInstall:
		return func() error { return runInstallation(cmdArgs) }
	case agents.SubcommandClaudeHook:
		return func() error { return agents.HandlePreToolUseHook(agents.Claude{}, os.Stdin, os.Stdout) }
	case agents.SubcommandCodexHook:
		return func() error { return agents.HandlePreToolUseHook(agents.Codex{}, os.Stdin, os.Stdout) }
	case agents.SubcommandSessionStart:
		return giveSessionInstructions

	default:
		return func() error {
			printUsage()
			return ErrUnknownArgument
		}
	}
}

func runInstallation(args []string) error {
	if len(args) == 0 {
		return ErrInvalidInstallUsage
	}

	var targets []agents.Agent
	for _, a := range args {
		t, ok := installTargets[a]
		if !ok {
			return ErrUnknownInstallTarget
		}
		targets = append(targets, t)
	}

	return agents.Install(targets)
}
