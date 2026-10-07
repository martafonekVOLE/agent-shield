package third_party

import (
	"agent-shield/internal/agent-shield/policy"
	"fmt"
	"os"
)

const (
	EnvProvider        = "AGENT_SHIELD_PROVIDER"
	EnvThreatFoxAPIKey = "THREATFOX_API_KEY"
)

type ProviderEnum string

const (
	ThreatFoxProvider = ProviderEnum(ProviderNameThreatFox)
)

func ResolveProviderEnum(name string) (ProviderEnum, error) {
	switch ProviderEnum(name) {
	case ThreatFoxProvider:
		return ThreatFoxProvider, nil
	default:
		return "", fmt.Errorf("unknown provider %q", name)
	}
}

func New(provider ProviderEnum, apiKey string) (policy.Provider, error) {
	switch provider {
	case ThreatFoxProvider:
		return NewThreatFox(apiKey), nil
	default:
		return nil, fmt.Errorf("unknown provider %q", provider)
	}
}

func FromEnv() (policy.Provider, error) {
	name := os.Getenv(EnvProvider)
	if name == "" {
		return nil, nil
	}

	provider, err := ResolveProviderEnum(name)
	if err != nil {
		return nil, err
	}

	switch provider {
	case ThreatFoxProvider:
		return New(provider, os.Getenv(EnvThreatFoxAPIKey))
	default:
		return nil, fmt.Errorf("unknown provider %q", name)
	}
}
