package main

import (
	"agent-shield/internal/agent-shield/cli"
	"log/slog"
	"os"
)

const (
	exitOK   = 0
	exitFail = 1
)

func main() {
	runFunction := cli.ArgParse(os.Args[1:])

	err := runFunction()
	if err != nil {
		slog.Error(err.Error())
		cli.PrintError(err)
		os.Exit(exitFail)
	}

	os.Exit(exitOK)
}
