package policy

import "context"

type Finding struct {
	IsMalicious bool
	Reason      *string
}

type Provider interface {
	Name() string
	Lookup(ctx context.Context, t Target) (*Finding, error)
}
