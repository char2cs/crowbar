package host

import (
	"context"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/clock"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/instance"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/guest"
	"github.com/char2cs/crowbar/api/internal/internal/system"
)

type echoInstance struct {
	mu    *sync.Mutex
	calls *[]string
}

func (i echoInstance) Call(
	_ context.Context,
	export string,
	_ ...any,
) (
	[]any,
	error,
) {
	i.mu.Lock()
	defer i.mu.Unlock()
	*i.calls = append(*i.calls, export)
	return []any{export}, nil
}

func (echoInstance) Usage() guest.Usage {
	return guest.Usage{Held: true, Memory: 512}
}

func (echoInstance) Close(
	_ context.Context,
) error {
	return nil
}

type echoOpener struct {
	instance echoInstance
}

func (o echoOpener) Open(
	_ context.Context,
) (
	instance.Instance,
	error,
) {
	return o.instance, nil
}

type silentReporter struct{}

func (silentReporter) Report(
	_ context.Context,
	_ error,
) {
}

func newEchoPool() (
	instances pool.Pool,
	calls *[]string,
) {
	calls = &[]string{}
	opener := echoOpener{instance: echoInstance{mu: &sync.Mutex{}, calls: calls}}
	return pool.New(opener, clock.New(system.NewClock()), silentReporter{}), calls
}

func TestRoutes(t *testing.T) {
	tests := []struct {
		name string
		via  Route
	}{
		{"call on the user lane", CallRoute(pool.Demand{Lane: pool.User, Kind: "act"})},
		{"call on the slot lane", CallRoute(pool.Demand{Lane: pool.Slot, Kind: "act"})},
		{"serve on the background lane", ServeRoute(pool.Demand{Lane: pool.Background, Kind: "act"})},
		{"coalesced background call", CoalesceRoute("folder-1")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instances, calls := newEchoPool()
			closeAfter(t, instances)

			results, err := tt.via(context.Background(), instances, "action", nil)

			require.NoError(t, err)
			require.Equal(t, []any{"action"}, results)
			require.Equal(t, []string{"action"}, *calls)
		})
	}
}

type waitingInstance struct {
	started chan struct{}
}

func (i waitingInstance) Call(
	ctx context.Context,
	_ string,
	_ ...any,
) (
	[]any,
	error,
) {
	i.started <- struct{}{}
	<-ctx.Done()
	return nil, ctx.Err()
}

func (waitingInstance) Usage() guest.Usage {
	return guest.Usage{Held: true, Memory: 512}
}

func (waitingInstance) Close(
	_ context.Context,
) error {
	return nil
}

type waitingOpener struct {
	instance waitingInstance
}

func (o waitingOpener) Open(
	_ context.Context,
) (
	instance.Instance,
	error,
) {
	return o.instance, nil
}

func TestRoutesRegisterTheBoundTraceForFailCall(t *testing.T) {
	tests := []struct {
		name string
		via  Route
	}{
		{"call", CallRoute(pool.Demand{Lane: pool.User, Kind: "act"})},
		{"serve", ServeRoute(pool.Demand{Lane: pool.User, Kind: "act"})},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { requireFailCallEndsRoute(t, tt.via) })
	}
}

func requireFailCallEndsRoute(
	t *testing.T,
	via Route,
) {
	t.Helper()
	started := make(chan struct{}, 1)
	opener := waitingOpener{instance: waitingInstance{started: started}}
	instances := pool.New(opener, clock.New(system.NewClock()), silentReporter{})
	closeAfter(t, instances)
	ctx := bound.Bind(context.Background(), model.Context{TraceID: "trace-1"})
	errs := make(chan error, 1)
	go func() {
		_, err := via(ctx, instances, "action", nil)
		errs <- err
	}()
	<-started

	require.NoError(t, instances.Excluder.FailCall(context.Background(), "trace-1", fault.Failed{Reason: "needs approval"}))

	err := <-errs
	require.ErrorIs(t, err, fault.ErrFailed)
	require.ErrorContains(t, err, "needs approval")
}

func closeAfter(
	t *testing.T,
	instances pool.Pool,
) {
	t.Helper()
	t.Cleanup(func() { require.NoError(t, instances.Lifecycle.Close(context.Background())) })
}

func (echoOpener) Close(
	context.Context,
) error {
	return nil
}

func (waitingOpener) Close(
	context.Context,
) error {
	return nil
}
