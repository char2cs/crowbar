package inspect_test

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainhealth "github.com/char2cs/crowbar/api/internal/domain/extension/health"
	"github.com/char2cs/crowbar/api/internal/domain/tool"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/containment"
	state "github.com/char2cs/crowbar/api/internal/engine/extension/internal/crash"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/host"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/inspect"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/instance"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/health"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/crash"
	"github.com/char2cs/crowbar/api/internal/testutil/memory"
)

const demoID = extension.ID("demo")

var errBroken = errors.New("broken")

type silent struct{}

func (silent) Emit(
	context.Context,
	any,
	event.Fact,
) error {
	return nil
}

type cache struct {
	entries int
	err     error
}

func (c cache) CacheEntries() (
	int,
	error,
) {
	return c.entries, c.err
}

type limits struct {
	err error
}

func (l limits) List(
	context.Context,
) (
	[]tool.Limits,
	error,
) {
	return nil, l.err
}

type targets struct {
	decoration.Store
	deleted []subject.Target
	err     error
}

func (s *targets) Advance(
	context.Context,
	string,
) (
	uint64,
	error,
) {
	return 7, s.err
}

func (s *targets) DeleteTarget(
	_ context.Context,
	_ string,
	target subject.Target,
) error {
	s.deleted = append(s.deleted, target)
	return nil
}

type world struct {
	ports     inspect.Ports
	contained containment.Containment
	targets   *targets
}

func newWorld(
	t *testing.T,
) *world {
	t.Helper()
	records := memory.NewBackend(func(held registry.Record) extension.ID { return held.ID })
	books := memory.NewBackend(func(held registry.Book) extension.ID { return held.Extension })
	contained := containment.New(time.Now, ignoreState)
	marked := &targets{}
	return &world{contained: contained, targets: marked, ports: inspect.Ports{
		Registry:    registry.New(records, books, silent{}),
		Containment: contained,
		Hosts:       host.NewTable(),
		Decorations: marked,
		Cache:       cache{entries: 3},
		Broker:      broker.Broker{},
		ToolLimits:  limits{},
		SafeMode:    &atomic.Pointer[health.SafeMode]{},
		Logger:      slog.New(slog.DiscardHandler),
	}}
}

func newInspected(
	t *testing.T,
	given *world,
) (
	inspect.Surface,
	inspect.Standing,
) {
	t.Helper()
	return inspect.New(given.ports)
}

func ignoreState(
	extension.ID,
	state.State,
) {
}

func raise(
	err error,
) func(context.Context) ([]any, error) {
	return func(
		context.Context,
	) (
		[]any,
		error,
	) {
		return nil, err
	}
}

func crashOnce(
	t *testing.T,
	given *world,
) {
	t.Helper()
	_, err := given.contained.Runner.Run(t.Context(), demoID, raise(&crash.Error{Action: "act", Cause: errBroken}))
	require.Error(t, err)
}

func failToStart(
	t *testing.T,
	given *world,
) {
	t.Helper()
	_, err := given.contained.Runner.Run(t.Context(), demoID, raise(fmt.Errorf("%w: %w", instance.ErrStart, errBroken)))
	require.Error(t, err)
}

func TestInspector(t *testing.T) {
	tests := []struct {
		name  string
		check func(t *testing.T, given *world)
	}{
		{"an unknown extension is named by its id", func(
			t *testing.T,
			given *world,
		) {
			t.Helper()
			_, standing := newInspected(t, given)
			assert.Equal(t, demoID.String(), standing.Name(demoID))
		}},
		{"a crashing extension is reported as crashed", func(
			t *testing.T,
			given *world,
		) {
			t.Helper()
			surface, standing := newInspected(t, given)
			for range ceiling.FailuresInARow {
				failToStart(t, given)
			}
			assert.True(t, standing.Crashed(demoID))
			assert.False(t, surface.On(demoID))
			assert.Equal(t, domainhealth.State("crashed"), surface.Health(demoID).State)
		}},
		{"the status counts crashes and cache entries", func(
			t *testing.T,
			given *world,
		) {
			t.Helper()
			surface, _ := newInspected(t, given)
			crashOnce(t, given)

			status, err := surface.Status(demoID)

			require.NoError(t, err)
			assert.EqualValues(t, 1, status.Crashes)
			assert.Equal(t, 3, status.CacheEntries)
		}},
		{"an unreadable compile cache fails the status", func(
			t *testing.T,
			given *world,
		) {
			t.Helper()
			given.ports.Cache = cache{err: errBroken}
			surface, _ := newInspected(t, given)

			_, err := surface.Status(demoID)

			require.ErrorIs(t, err, errBroken)
		}},
		{"unreadable tool limits are reported", func(
			t *testing.T,
			given *world,
		) {
			t.Helper()
			given.ports.ToolLimits = limits{err: errBroken}
			surface, _ := newInspected(t, given)

			_, err := surface.LeftOutBy(t.Context(), demoID)

			require.ErrorIs(t, err, errBroken)
		}},
		{"a cancelled read of the keychain is refused", func(
			t *testing.T,
			given *world,
		) {
			t.Helper()
			surface, _ := newInspected(t, given)
			ctx, cancel := context.WithCancel(t.Context())
			cancel()

			_, err := surface.KeychainAvailable(ctx)

			require.ErrorIs(t, err, context.Canceled)
		}},
		{"safe mode is empty until a boot blames somebody", func(
			t *testing.T,
			given *world,
		) {
			t.Helper()
			surface, _ := newInspected(t, given)
			assert.False(t, surface.SafeMode().Active)

			given.ports.SafeMode.Store(&health.SafeMode{Active: true, Blamed: []extension.ID{demoID}})

			assert.Equal(t, []extension.ID{demoID}, surface.SafeMode().Blamed)
		}},
		{"a slot revision that cannot advance reads as none", func(
			t *testing.T,
			given *world,
		) {
			t.Helper()
			surface, _ := newInspected(t, given)
			assert.EqualValues(t, 7, surface.Advance("space"))

			given.targets.err = errBroken

			assert.Zero(t, surface.Advance("space"))
		}},
		{"a deleted target keeps its kind and id", func(
			t *testing.T,
			given *world,
		) {
			t.Helper()
			surface, _ := newInspected(t, given)

			require.NoError(t, surface.DeleteTarget(t.Context(), "space", "thread", "t1"))

			assert.Equal(t, []subject.Target{{Kind: "thread", ID: "t1"}}, given.targets.deleted)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.check(t, newWorld(t))
		})
	}
}
