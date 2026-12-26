package bus_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/bus"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/signal"
)

var _ signal.Emitter = (*bus.Bus)(nil)

func TestEmit_DeliversTheFactThroughTheOutbox(
	t *testing.T,
) {
	b := newRig().open(t)
	in := newInbox()
	require.NoError(t, b.Subscribe(context.Background(), "watcher", nil, in.handle))

	require.NoError(t, b.Emit(context.Background(), nil, fact("emitted")))

	require.NoError(t, b.Drain(context.Background()))
	requireEveryInbox(t, []inbox{in}, []string{"emitted"})
}

func TestEmit_RefusesASignal(
	t *testing.T,
) {
	b := newRig().open(t)

	err := b.Emit(context.Background(), nil, event.Fact{ID: "s", Name: event.FsChanged})

	require.ErrorIs(t, err, bus.ErrSignal)
}
