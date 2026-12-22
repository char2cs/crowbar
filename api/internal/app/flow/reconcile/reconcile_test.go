package reconcile_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type fakeBus struct {
	subscribed []string
}

func (f *fakeBus) Follow(
	_ context.Context,
	subscriber string,
	_ func(ctx context.Context, fact event.Fact) error,
) error {
	f.subscribed = append(f.subscribed, subscriber)
	return nil
}

func TestNew(t *testing.T) {
	bus := &fakeBus{}

	flows := reconcile.New(reconcile.Deps{Bus: bus})
	require.NoError(t, flows.Follow.Start(t.Context()))

	assert.Equal(t, []string{"reconcile"}, bus.subscribed)
	assert.NotNil(t, flows.Boot)
	assert.NotNil(t, flows.Resume)
	assert.NotNil(t, flows.Removals)
}
