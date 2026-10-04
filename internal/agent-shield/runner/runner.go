package runner

import (
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
)

const (
	proxySchemePrefix   = "http://"
	noProxyValue        = "localhost,127.0.0.1,::1"
	agentShieldEnvVar   = "AGENT_SHIELD"
	agentShieldEnvValue = "1"
)

var proxyEnvNames = map[string]bool{
	"HTTP_PROXY":  true,
	"HTTPS_PROXY": true,
	"NO_PROXY":    true,
	"ALL_PROXY":   true,
	"FTP_PROXY":   true,
}

func Run(proxyAddr string, argv []string) error {
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Env = buildEnv(os.Environ(), proxyAddr)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err := cmd.Start()
	if err != nil {
		return err
	}

	sigCh := make(chan os.Signal, 8)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(sigCh)

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()

	for {
		select {
		case sig := <-sigCh:
			switch sig {
			case syscall.SIGINT:
			default:
				_ = cmd.Process.Signal(sig)
			}
		case err := <-done:
			return err
		}
	}
}

func buildEnv(base []string, proxyAddr string) []string {
	env := make([]string, 0, len(base)+6)
	for _, kv := range base {
		name, _, ok := strings.Cut(kv, "=")
		if !ok {
			continue
		}
		if proxyEnvNames[strings.ToUpper(name)] {
			continue
		}
		env = append(env, kv)
	}

	proxyURL := proxySchemePrefix + proxyAddr
	env = append(env,
		"HTTP_PROXY="+proxyURL,
		"HTTPS_PROXY="+proxyURL,
		"http_proxy="+proxyURL,
		"https_proxy="+proxyURL,
		"NO_PROXY="+noProxyValue,
		"no_proxy="+noProxyValue,
		agentShieldEnvVar+"="+agentShieldEnvValue,
	)
	return env
}
