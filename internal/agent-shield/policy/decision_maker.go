package policy

import (
	"agent-shield/internal/agent-shield/baseline"
	"context"
	"time"
)

const (
	SourceBaseline     = "baseline"
	SourceDefault      = "default"
	blockMessagePrefix = "blocked by agent-shield: "
	tiLookupTimeout    = 2 * time.Second
)

const (
	Allow Action = iota
	Block
)

type Target struct {
	Host string
	Port string
	URL  string
	// PlainHTTP is set by the proxy's plain-HTTP forward path (never for a
	// CONNECT/HTTPS tunnel) — there's no TLS/cert involved at all.
	PlainHTTP bool
}

type DecisionMaker struct {
	Rules      baseline.RuleSet
	TIProvider Provider
}

// NewDecisionMaker takes a nil provider when no TI provider is configured —
// Decide then falls back to baseline-only evaluation.
func NewDecisionMaker(provider Provider) *DecisionMaker {
	return &DecisionMaker{
		Rules:      baseline.Current(),
		TIProvider: provider,
	}
}

func (d *DecisionMaker) Decide(t Target) Decision {
	if p, ok := d.Rules.Blocked(t.Host); ok {
		return Decision{Action: Block, Reason: "baseline: " + p, Source: SourceBaseline}
	}
	if p, ok := d.Rules.Allowed(t.Host); ok {
		return Decision{Action: Allow, Reason: "baseline: " + p, Source: SourceBaseline}
	}

	if t.PlainHTTP {
		return Decision{Action: Block, Reason: "plain HTTP (no TLS)", Source: SourceDefault}
	}

	if d.TIProvider != nil {
		ctx, cancel := context.WithTimeout(context.Background(), tiLookupTimeout)
		defer cancel()

		// on_error: allow — a failed/timed-out lookup just falls through to default allow below.
		finding, err := d.TIProvider.Lookup(ctx, t)
		if err == nil && finding != nil && finding.IsMalicious {
			return Decision{Action: Block, Reason: *finding.Reason, Source: d.TIProvider.Name()}
		}
	}

	return Decision{Action: Allow, Source: SourceDefault}
}

type Action int

type Decision struct {
	Action Action
	Reason string
	Source string
}

func (d Decision) Message() string {
	return blockMessagePrefix + d.Reason + " [" + d.Source + "]"
}
