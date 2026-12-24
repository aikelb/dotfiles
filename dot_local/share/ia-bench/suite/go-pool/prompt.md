Write the file `pool.go` of a Go package called `pool`:

```go
// Map calls fn for every item, with at most limit calls at the same time, and returns the results in the order of the items.
func Map[T, R any](ctx context.Context, items []T, limit int, fn func(context.Context, T) (R, error)) ([]R, error)
```

- If a call fails, the context the other calls receive is cancelled, no more calls start, and Map returns nil and that
  error: the first one that happened, not the ones caused by the cancellation.
- If `ctx` is cancelled, no more calls start, and Map returns nil and the error of the context (`ctx.Err()`), unless a
  call had failed before.
- Map does not return until all the calls it started have finished, and leaves no goroutines behind.
- If fn panics, Map panics in the goroutine that called it, with the same value, after the other calls have finished.
- A limit lower than 1 counts as 1. Without items, it returns an empty slice that is not nil, even if ctx is cancelled.
