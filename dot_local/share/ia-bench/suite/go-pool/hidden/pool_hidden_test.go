package pool

import (
	"context"
	"errors"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

var bg = context.Background()

func numbers(n int) []int {
	items := make([]int, n)
	for i := range items {
		items[i] = i
	}
	return items
}

func TestOrder(t *testing.T) {
	got, err := Map(bg, numbers(40), 8, func(_ context.Context, i int) (int, error) {
		time.Sleep(time.Duration(40-i) * 100 * time.Microsecond)
		return i * i, nil
	})
	if err != nil || len(got) != 40 {
		t.Fatal(got, err)
	}
	for i, r := range got {
		if r != i*i {
			t.Fatal(got)
		}
	}
}

func TestLimit(t *testing.T) {
	for limit, want := range map[int]int32{3: 3, 0: 1, -5: 1, 1: 1} {
		var now, most atomic.Int32
		_, err := Map(bg, numbers(12), limit, func(context.Context, int) (int, error) {
			n := now.Add(1)
			for m := most.Load(); n > m && !most.CompareAndSwap(m, n); m = most.Load() {
			}
			time.Sleep(3 * time.Millisecond)
			now.Add(-1)
			return 0, nil
		})
		if err != nil || most.Load() != want {
			t.Errorf("limit %d: %d at once, %v", limit, most.Load(), err)
		}
	}
}

func TestFirstError(t *testing.T) {
	boom := errors.New("boom")
	var calls, running atomic.Int32
	got, err := Map(bg, numbers(50), 4, func(ctx context.Context, i int) (int, error) {
		calls.Add(1)
		running.Add(1)
		defer running.Add(-1)
		if i == 3 {
			time.Sleep(5 * time.Millisecond)
			return 0, boom
		}
		<-ctx.Done()
		time.Sleep(10 * time.Millisecond)
		return 0, ctx.Err()
	})
	if got != nil || err != boom || calls.Load() != 4 || running.Load() != 0 {
		t.Error(got, err, calls.Load(), running.Load())
	}
}

func TestCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(bg)
	var calls atomic.Int32
	got, err := Map(ctx, numbers(50), 2, func(context.Context, int) (int, error) {
		if calls.Add(1) == 2 {
			cancel()
		}
		time.Sleep(5 * time.Millisecond)
		return 0, nil // does not look at the context
	})
	if got != nil || !errors.Is(err, context.Canceled) || calls.Load() > 3 {
		t.Error(got, err, calls.Load())
	}
	calls.Store(0)
	if _, err = Map(ctx, numbers(5), 2, func(context.Context, int) (int, error) { calls.Add(1); return 0, nil }); !errors.Is(err, context.Canceled) || calls.Load() != 0 {
		t.Error(err, calls.Load())
	}
}

func TestEmpty(t *testing.T) {
	ctx, cancel := context.WithCancel(bg)
	cancel()
	got, err := Map(ctx, nil, 4, func(context.Context, int) (string, error) { return "", nil })
	if got == nil || len(got) != 0 || err != nil {
		t.Error(got, err)
	}
}

func TestPanic(t *testing.T) {
	var running atomic.Int32
	defer func() {
		if v := recover(); v != "ouch" || running.Load() != 0 {
			t.Error(v, running.Load())
		}
	}()
	_, _ = Map(bg, numbers(20), 3, func(ctx context.Context, i int) (int, error) {
		running.Add(1)
		defer running.Add(-1)
		if i == 1 {
			panic("ouch")
		}
		<-ctx.Done()
		time.Sleep(10 * time.Millisecond)
		return 0, nil
	})
	t.Error("it did not panic")
}

func TestNoGoroutinesLeft(t *testing.T) {
	before := runtime.NumGoroutine()
	for range 20 {
		_, _ = Map(bg, numbers(30), 5, func(_ context.Context, i int) (int, error) {
			if i == 7 {
				return 0, errors.New("x")
			}
			return i, nil
		})
	}
	time.Sleep(20 * time.Millisecond)
	if after := runtime.NumGoroutine(); after > before+1 {
		t.Error(before, after)
	}
}
