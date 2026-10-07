package policy

import (
	"agent-shield/internal/agent-shield/baseline"
	"context"
	"errors"
	"testing"
)

type fakeProvider struct {
	name    string
	finding *Finding
	err     error
}

func (f fakeProvider) Name() string { return f.name }

func (f fakeProvider) Lookup(ctx context.Context, t Target) (*Finding, error) {
	return f.finding, f.err
}

func TestDecide_BlocklistWins(t *testing.T) {
	dm := &DecisionMaker{Rules: baseline.RuleSet{Blocklist: []string{"evil.com"}}}

	got := dm.Decide(Target{Host: "sub.evil.com"})
	if got.Action != Block || got.Source != SourceBaseline {
		t.Errorf("got %+v, want block from baseline blocklist", got)
	}
}

func TestDecide_AllowlistAllows(t *testing.T) {
	dm := &DecisionMaker{Rules: baseline.RuleSet{Allowlist: []string{"github.com"}}}

	got := dm.Decide(Target{Host: "sub.github.com"})
	if got.Action != Allow || got.Source != SourceBaseline {
		t.Errorf("got %+v, want allow from baseline allowlist", got)
	}
}

func TestDecide_BlocklistBeatsAllowlistForSameHost(t *testing.T) {
	dm := &DecisionMaker{Rules: baseline.RuleSet{Allowlist: []string{"evil.com"}, Blocklist: []string{"evil.com"}}}

	got := dm.Decide(Target{Host: "evil.com"})
	if got.Action != Block {
		t.Errorf("got %+v, want blocklist to win over allowlist", got)
	}
}

func TestDecide_DefaultAllow(t *testing.T) {
	dm := &DecisionMaker{}

	got := dm.Decide(Target{Host: "unknown.example"})
	if got.Action != Allow || got.Source != SourceDefault {
		t.Errorf("got %+v, want default allow with no provider configured", got)
	}
}

func TestDecide_ProviderFindingBecomesBlock(t *testing.T) {
	reason := "botnet_cc"
	dm := &DecisionMaker{TIProvider: fakeProvider{name: "fake", finding: &Finding{IsMalicious: true, Reason: &reason}}}

	got := dm.Decide(Target{Host: "unknown.example"})
	if got.Action != Block || got.Source != "fake" || got.Reason != "botnet_cc" {
		t.Errorf("got %+v, want block from TI provider's finding", got)
	}
}

func TestDecide_ProviderErrorFallsBackToAllow(t *testing.T) {
	dm := &DecisionMaker{TIProvider: fakeProvider{name: "fake", err: errors.New("TI unreachable")}}

	got := dm.Decide(Target{Host: "unknown.example"})
	if got.Action != Allow || got.Source != SourceDefault {
		t.Errorf("got %+v, want default allow on provider error (on_error: allow)", got)
	}
}

func TestDecide_BaselineBlocklistBeatsProvider(t *testing.T) {
	dm := &DecisionMaker{
		Rules:      baseline.RuleSet{Blocklist: []string{"evil.com"}},
		TIProvider: fakeProvider{name: "fake", finding: nil},
	}

	got := dm.Decide(Target{Host: "evil.com"})
	if got.Action != Block || got.Source != SourceBaseline {
		t.Errorf("got %+v, want baseline blocklist to win over TI provider", got)
	}
}

func TestDecide_PlainHTTPBlockedByDefault(t *testing.T) {
	dm := &DecisionMaker{}

	got := dm.Decide(Target{Host: "unknown.example", PlainHTTP: true})
	if got.Action != Block || got.Source != SourceDefault {
		t.Errorf("got %+v, want plain HTTP blocked by default", got)
	}
}

func TestDecide_PlainHTTPAllowedViaBaseline(t *testing.T) {
	dm := &DecisionMaker{Rules: baseline.RuleSet{Allowlist: []string{"example.com"}}}

	got := dm.Decide(Target{Host: "example.com", PlainHTTP: true})
	if got.Action != Allow || got.Source != SourceBaseline {
		t.Errorf("got %+v, want baseline allowlist to override the plain-HTTP default block", got)
	}
}

func TestDecider_UsesRealEmbeddedBaseline(t *testing.T) {
	// mpech.net je zabudovaný placeholder v baseline.yaml.
	got := NewDecisionMaker(nil).Decide(Target{Host: "mpech.net"})
	if got.Action != Block || got.Source != SourceBaseline {
		t.Errorf("got %+v, want the real embedded baseline to block mpech.net", got)
	}
}
