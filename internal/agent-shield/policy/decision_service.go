package policy

import "context"

// FirstHit runs fns concurrently and returns the first non-nil result.
// Once a result is found, the remaining fns are cancelled via ctx.
// Errors are only reported if no fn produces a result.
func FirstHit[T any](ctx context.Context, fns ...func(context.Context) (*T, error)) (*T, error) {
	if len(fns) == 0 {
		return nil, nil
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	type outcome struct {
		result *T
		err    error
	}
	results := make(chan outcome, len(fns))

	for _, fn := range fns {
		go func(fn func(context.Context) (*T, error)) {
			r, err := fn(ctx)
			results <- outcome{r, err}
		}(fn)
	}

	var firstErr error
	for range fns {
		o := <-results
		if o.err != nil {
			if firstErr == nil {
				firstErr = o.err
			}
			continue
		}
		if o.result != nil {
			cancel()
			return o.result, nil
		}
	}
	return nil, firstErr
}
