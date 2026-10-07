package cli

import (
	"agent-shield/internal/agent-shield/agents"
	"agent-shield/internal/agent-shield/baseline"
	"agent-shield/internal/agent-shield/logger"
	"agent-shield/internal/agent-shield/policy"
	"agent-shield/internal/agent-shield/server"
	thirdparty "agent-shield/internal/agent-shield/third-party"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

var (
	ErrUnableToStartProxy  = errors.New("unable to start proxy")
	ErrWhileRunningAgent   = errors.New("error while running agent")
	ErrResolvingTIResource = errors.New("error while resolving TI resource")
)

func startServer(args []string) error {
	provider, err := thirdparty.FromEnv()
	if err != nil {
		return fmt.Errorf("%w: %w", ErrResolvingTIResource, err)
	}

	srv := server.New(logger.NewFileAuditLogger(), policy.NewDecisionMaker(provider))

	addr, sockPath, err := srv.Start()
	if err != nil {
		return fmt.Errorf("%w: %w", ErrUnableToStartProxy, err)
	}
	defer srv.Close()

	err = agents.Run(addr, sockPath, srv.Done(), args)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrWhileRunningAgent, err)
	}

	return nil
}

func installShield(args []string) error {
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

func editBaseline(add func([]string) error, args []string) error {
	var domains []string
	for part := range strings.SplitSeq(strings.Join(args, ","), ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			domains = append(domains, part)
		}
	}
	if len(domains) == 0 {
		return ErrMissingDomain
	}

	return add(domains)
}

func rebuildShield() error {
	root, err := baseline.ModuleRoot()
	if err != nil {
		return fmt.Errorf("%w: %w", ErrRebuildFailed, err)
	}

	cmd := exec.Command("go", "install", "./cmd/agent-shield")
	cmd.Dir = root
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%w: %w", ErrRebuildFailed, err)
	}
	return nil
}
