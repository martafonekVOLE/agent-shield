package cli

import (
	"agent-shield/internal/agent-shield/agents"
	"agent-shield/internal/agent-shield/baseline"
	"errors"
	"os"
)

type Command func() error

var (
	ErrNotImplemented       = errors.New("not implemented")
	ErrUnknownArgument      = errors.New("unknown argument")
	ErrUnknownInstallTarget = errors.New("unknown install target")
	ErrInvalidInstallUsage  = errors.New("invalid install usage, usage: agent-shield install --claude|--codex [--claude --codex ...]")
	ErrMissingDomain        = errors.New("usage: agent-shield allow|block <domain>[,<domain>...]")
	ErrRebuildFailed        = errors.New("rebuilding agent-shield failed")
)

const (
	CmdRun            = "run"
	CmdLog            = "log"
	CmdInstall        = "install"
	CmdAllow          = "allow"
	CmdBlock          = "block"
	CmdUnallow        = "unallow"
	CmdUnblock        = "unblock"
	CmdRebuild        = "rebuild"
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
		return func() error { return startServer(cmdArgs) }
	case CmdLog:
		return func() error { return ErrNotImplemented }
	case CmdInstall:
		return func() error { return installShield(cmdArgs) }
	case CmdAllow:
		return func() error { return editBaseline(baseline.AddAllow, cmdArgs) }
	case CmdBlock:
		return func() error { return editBaseline(baseline.AddBlock, cmdArgs) }
	case CmdUnallow:
		return func() error { return editBaseline(baseline.RemoveAllow, cmdArgs) }
	case CmdUnblock:
		return func() error { return editBaseline(baseline.RemoveBlock, cmdArgs) }
	case CmdRebuild:
		return func() error { return rebuildShield() }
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
