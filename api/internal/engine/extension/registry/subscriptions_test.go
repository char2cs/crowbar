package registry_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/delivery"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

var _ delivery.DeliverRoster = (*registry.Registry)(nil)

type subscribesCase struct {
	name     string
	disabled bool
	id       domain.ExtensionID
	event    event.Name
	want     bool
}

func TestSubscribes(t *testing.T) {
	tests := []subscribesCase{
		{name: "an event the manifest subscribes to", id: gitID, event: event.ThreadCreated, want: true},
		{name: "a signal the manifest subscribes to", id: gitID, event: event.FsChanged, want: true},
		{name: "an event delivered without a subscription", id: gitID, event: event.PermissionGranted, want: true},
		{name: "an event it never subscribed to", id: gitID, event: event.ThreadDeleted},
		{name: "a disabled extension", disabled: true, id: gitID, event: event.ThreadCreated},
		{name: "an unknown extension", id: "other", event: event.ThreadCreated},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c subscribesCase) check(t *testing.T) {
	ctx := context.Background()
	e := newEnrolment(t)
	require.NoError(t, e.enroll("1.0.0"))
	if c.disabled {
		require.NoError(t, e.registry.Disable(ctx, gitID))
	}

	got, err := e.registry.Subscribes(ctx, c.id, c.event)

	require.NoError(t, err)
	assert.Equal(t, c.want, got)
}

func TestSubscribingIsTheEnabledExtensions(t *testing.T) {
	ctx := context.Background()
	e := newEnrolment(t)
	require.NoError(t, e.enroll("1.0.0"))
	assert.Equal(t, []domain.ExtensionID{gitID}, e.registry.Subscribing())

	require.NoError(t, e.registry.Disable(ctx, gitID))

	assert.Empty(t, e.registry.Subscribing())
}
