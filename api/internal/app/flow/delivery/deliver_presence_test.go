package delivery_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/event/journal"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/delivery"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type presenceBus struct {
	heads   journal.Cursor
	headErr error
	subErr  error
	from    map[string]int64
	handler func(ctx context.Context, fact event.Fact) error
}

func (b *presenceBus) Head(
	context.Context,
) (
	journal.Cursor,
	error,
) {
	return b.heads, b.headErr
}

func (b *presenceBus) Subscribe(
	_ context.Context,
	_ string,
	from map[string]int64,
	handler func(ctx context.Context, fact event.Fact) error,
) error {
	b.from = from
	b.handler = handler
	return b.subErr
}

type presenceExtensions struct {
	opened    []string
	closed    []string
	closedErr error
}

func (e *presenceExtensions) SpaceOpened(
	spaceID string,
) {
	e.opened = append(e.opened, spaceID)
}

func (e *presenceExtensions) SpaceClosed(
	_ context.Context,
	spaceID string,
) error {
	e.closed = append(e.closed, spaceID)
	return e.closedErr
}

func TestDeliverPresence(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name       string
		fact       event.Fact
		closedErr  error
		wantOpened []string
		wantClosed []string
		wantErr    error
	}{
		{name: "an opened space reaches the extension host", fact: event.Fact{Name: event.SpaceOpened, Target: "s1"}, wantOpened: []string{"s1"}},
		{name: "a closed space reaches the extension host", fact: event.Fact{Name: event.SpaceClosed, Target: "s1"}, wantClosed: []string{"s1"}},
		{name: "another fact is ignored", fact: event.Fact{Name: event.FolderCreated, Target: "s1"}},
		{name: "a close that fails is reported", fact: event.Fact{Name: event.SpaceClosed, Target: "s1"}, closedErr: boom, wantClosed: []string{"s1"}, wantErr: boom},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			bus := &presenceBus{heads: journal.Cursor{"presence": 7}}
			held := &presenceExtensions{closedErr: tc.closedErr}
			require.NoError(t, delivery.NewDeliverPresence(bus, held).Start(t.Context()))

			err := bus.handler(t.Context(), tc.fact)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.wantOpened, held.opened)
			assert.Equal(t, tc.wantClosed, held.closed)
		})
	}
}

func TestDeliverPresence_BootIgnoresEarlierPresence(t *testing.T) {
	bus := &presenceBus{heads: journal.Cursor{"presence": 7}}

	require.NoError(t, delivery.NewDeliverPresence(bus, &presenceExtensions{}).Start(t.Context()))

	assert.Equal(t, map[string]int64{"presence": 7}, bus.from)
}

func TestDeliverPresence_StartFailures(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name string
		bus  *presenceBus
	}{
		{name: "the head is unreadable", bus: &presenceBus{headErr: boom}},
		{name: "the subscription is refused", bus: &presenceBus{subErr: boom}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := delivery.NewDeliverPresence(tc.bus, &presenceExtensions{}).Start(t.Context())

			require.ErrorIs(t, err, boom)
		})
	}
}
