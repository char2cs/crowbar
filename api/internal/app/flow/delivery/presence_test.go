package delivery_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/delivery"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/journal"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type headBus struct {
	subscribed []string
}

func (b *headBus) Head(
	context.Context,
) (
	journal.Cursor,
	error,
) {
	return nil, nil
}

func (b *headBus) Subscribe(
	_ context.Context,
	subscriber string,
	_ map[string]int64,
	_ func(context.Context, event.Fact) error,
) error {
	b.subscribed = append(b.subscribed, subscriber)
	return nil
}

type silentExtensions struct{}

func (silentExtensions) SpaceOpened(
	string,
) {
}

func (silentExtensions) SpaceClosed(
	context.Context,
	string,
) error {
	return nil
}

func (silentExtensions) ThreadOpened(
	thread.ID,
) {
}

func (silentExtensions) ThreadClosed(
	thread.ID,
) {
}

func TestNewPresence(t *testing.T) {
	bus := &headBus{}

	require.NoError(t, delivery.NewPresence(bus, silentExtensions{}).Start(t.Context()))

	assert.Equal(t, []string{"delivery-presence"}, bus.subscribed)
}
