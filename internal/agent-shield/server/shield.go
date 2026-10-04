package server

import (
	"agent-shield/internal/agent-shield/logger"
	"agent-shield/internal/agent-shield/resolver"
	"agent-shield/internal/agent-shield/runner"
	"errors"
	"fmt"
)

var (
	ErrUnableToStartProxy = errors.New("unable to start proxy")
	ErrWhileRunningAgent  = errors.New("error while running agent")
)

func Run(args []string) error {
	proxy := New(logger.NewFileAuditLogger(), resolver.NewDecider())

	addr, err := proxy.Start()
	if err != nil {
		return fmt.Errorf("%w: %w", ErrUnableToStartProxy, err)
	}
	defer proxy.Close()

	err = runner.Run(addr, args)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrWhileRunningAgent, err)
	}

	return nil
}
