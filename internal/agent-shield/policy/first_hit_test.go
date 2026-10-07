package policy

import (
	"context"
	"testing"
	"time"
)

func TestFirstHit_WaitsForSlowerHitAfterFastNil(t *testing.T) {
	fastNil := func(ctx context.Context) (*string, error) {
		return nil, nil
	}
	slowHit := func(ctx context.Context) (*string, error) {
		time.Sleep(20 * time.Millisecond)
		v := "found"
		return &v, nil
	}

	got, err := FirstHit(context.Background(), fastNil, slowHit)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got == nil || *got != "found" {
		t.Errorf("got %v, want the slower fn's hit to still be picked up", got)
	}
}

func TestFirstHit_AllNilReturnsNil(t *testing.T) {
	nilFn := func(ctx context.Context) (*string, error) { return nil, nil }

	got, err := FirstHit(context.Background(), nilFn, nilFn)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != nil {
		t.Errorf("got %v, want nil when nothing is found", got)
	}
}

func TestFirstHit_FastHitCancelsSlowerCall(t *testing.T) {
	hit := func(ctx context.Context) (*string, error) {
		v := "fast hit"
		return &v, nil
	}
	cancelled := make(chan bool, 1)
	slow := func(ctx context.Context) (*string, error) {
		select {
		case <-ctx.Done():
			cancelled <- true
		case <-time.After(time.Second):
			cancelled <- false
		}
		return nil, ctx.Err()
	}

	got, err := FirstHit(context.Background(), hit, slow)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got == nil || *got != "fast hit" {
		t.Fatalf("got %v, want the fast hit", got)
	}
	if !<-cancelled {
		t.Error("expected the slower call to be cancelled, not time out")
	}
}
