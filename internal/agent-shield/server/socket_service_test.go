package server

import (
	"agent-shield/internal/agent-shield/agents"
	"agent-shield/internal/agent-shield/policy"
	"io"
	"log/slog"
	"testing"
)

func TestDecideSocket_RoundTrips(t *testing.T) {
	s := New(slog.New(slog.NewTextHandler(io.Discard, nil)), policy.NewDecisionMaker(nil))

	_, sockPath, err := s.Start()
	if err != nil {
		t.Fatalf("Start() error: %v", err)
	}
	defer s.Close()

	// mpech.net je zabudovaný placeholder v baseline.yaml.
	got, ok := agents.DecideViaSocket(sockPath, policy.Target{Host: "sub.mpech.net"})
	if !ok {
		t.Fatal("expected socket to respond")
	}
	if got.Action != policy.Block || got.Source != policy.SourceBaseline {
		t.Errorf("got %+v, want baseline block", got)
	}

	got, ok = agents.DecideViaSocket(sockPath, policy.Target{Host: "fine.example"})
	if !ok {
		t.Fatal("expected socket to respond")
	}
	if got.Action != policy.Allow {
		t.Errorf("got %+v, want allow", got)
	}
}

func TestDecideSocket_UnreachablePathFallsBack(t *testing.T) {
	_, ok := agents.DecideViaSocket("/nonexistent/agent-shield-test.sock", policy.Target{Host: "evil.com"})
	if ok {
		t.Error("expected ok=false for an unreachable socket path")
	}
}
