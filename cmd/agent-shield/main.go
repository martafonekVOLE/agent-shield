package main

import (
	"agent-shield/internal/proxy"
	"agent-shield/internal/runner"
	"fmt"
	"log/slog"
	"os"
)

const (
	ErrCodeOk   = 0
	ErrCodeFail = 1
)

const (
	ArgRun = "run"
	ArgLog = "log"
)

const (
	ErrNotImplemented    = "not implemented"
	ErrUnknownArgument   = "unknown argument"
	ErrUnableStartProxy  = "unable to start proxy"
	ErrWhileRunningProxy = "error running agent"
)

func main() {
	runFunction, err := argParse(os.Args[1:])
	if err != nil {
		slog.Error(err.Error())
		usage()
		os.Exit(ErrCodeFail)
	}

	err = runFunction()
	if err != nil {
		slog.Error(err.Error())
		os.Exit(ErrCodeFail)
	}

	os.Exit(ErrCodeOk)
}

func run(args []string) error {
	p := proxy.New(newFileAuditLogger())
	addr, err := p.Start()
	if err != nil {
		return fmt.Errorf(ErrUnableStartProxy+": %w", err)
	}
	defer p.Close()

	err = runner.Run(addr, args)
	if err != nil {
		return fmt.Errorf(ErrWhileRunningProxy+": %w", err)
	}

	return nil
}
