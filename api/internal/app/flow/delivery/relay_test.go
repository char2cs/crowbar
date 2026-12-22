package delivery_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/delivery"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type emptyRoster struct{}

func (emptyRoster) Subscribing() []extension.ID {
	return nil
}

func (emptyRoster) Subscribes(
	context.Context,
	extension.ID,
	event.Name,
) (
	bool,
	error,
) {
	return false, nil
}

func TestNewRelay(t *testing.T) {
	bus := &fakeBus{}

	require.NoError(t, delivery.NewRelay(bus, emptyRoster{}, nil, nil, nil).Start(t.Context()))

	assert.NotNil(t, bus.handler)
}
