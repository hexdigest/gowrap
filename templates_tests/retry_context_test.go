package templatestests

import (
	"context"
	"errors"
	"testing"
	"time"
)

type retryContextImpl struct {
	TestInterface
	call func() (string, string, error)
}

func (i retryContextImpl) F(context.Context, string, ...string) (string, string, error) {
	return i.call()
}

func TestRetryContextError(t *testing.T) {
	for _, deadline := range []bool{false, true} {
		name := "canceled"
		want := context.Canceled
		ctx, cancel := context.WithCancel(context.Background())
		if deadline {
			cancel()
			name = "deadline exceeded"
			want = context.DeadlineExceeded
			ctx, cancel = context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
		}
		t.Run(name, func(t *testing.T) {
			defer cancel()
			calls := 0
			impl := retryContextImpl{call: func() (string, string, error) {
				calls++
				cancel()
				return "first", "second", errors.New("operation failed")
			}}
			wrapped := NewTestInterfaceWithRetry(impl, 2, time.Hour)
			first, second, err := wrapped.F(ctx, "")
			if !errors.Is(err, want) {
				t.Errorf("error = %v, want %v", err, want)
			}
			if first != "first" || second != "second" || calls != 1 {
				t.Errorf("results = (%q, %q), calls = %d", first, second, calls)
			}
		})
	}
}
