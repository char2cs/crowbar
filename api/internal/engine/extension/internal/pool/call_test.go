package pool_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/guest"
)

func TestCallPassesArguments(t *testing.T) {
	r := newRig()

	done := r.call(pool.Slot, "a", 2)
	rec := <-r.opener.started

	require.Equal(t, []any{"a", 2}, rec.args)
	finish(t, rec, done)
}

type instantInstance struct{}

func (instantInstance) Call(
	context.Context,
	string,
	...any,
) (
	[]any,
	error,
) {
	return nil, nil
}

func (instantInstance) Close(context.Context) error { return nil }

func (instantInstance) Usage() guest.Usage { return guest.Usage{} }

type instantOpener struct{}

func (instantOpener) Open(
	context.Context,
) (
	pool.Instance,
	error,
) {
	return instantInstance{}, nil
}

type neverClock struct{}

func (neverClock) After(time.Duration) <-chan time.Time { return nil }

type discardReporter struct{}

func (discardReporter) Report(
	context.Context,
	error,
) {
}

func BenchmarkColdActivation(b *testing.B) {
	ctx := context.Background()
	for range b.N {
		p := pool.New(instantOpener{}, neverClock{}, discardReporter{})
		if _, err := p.Call(ctx, pool.User, actionExport); err != nil {
			b.Fatal(err)
		}
		if err := p.Close(ctx); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkWarmCall(b *testing.B) {
	ctx := context.Background()
	p := pool.New(instantOpener{}, neverClock{}, discardReporter{})
	for range b.N {
		if _, err := p.Call(ctx, pool.User, actionExport); err != nil {
			b.Fatal(err)
		}
	}
	if err := p.Close(ctx); err != nil {
		b.Fatal(err)
	}
}
