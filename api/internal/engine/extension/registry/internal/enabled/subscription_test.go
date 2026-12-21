package enabled_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
)

func subscriber() contribution.Entry {
	return contribution.Entry{ID: "alpha", Contributions: contribution.Set{
		Events: contribution.Events{Subscribe: []string{event.ThreadCreated.String(), event.FsChanged.String()}},
	}}
}

type testSubscribesCase struct {
	name     string
	disabled bool
	id       domainextension.ID
	event    event.Name
	want     bool
}

func TestSubscribes(t *testing.T) {
	tests := []testSubscribesCase{
		{"an event the manifest subscribes to", false, "alpha", event.ThreadCreated, true},
		{"a signal the manifest subscribes to", false, "alpha", event.FsChanged, true},
		{"an event delivered without a subscription", false, "alpha", event.PermissionGranted, true},
		{"an event it never subscribed to", false, "alpha", event.ThreadDeleted, false},
		{"a disabled extension", true, "alpha", event.ThreadCreated, false},
		{"an unknown extension", false, "other", event.ThreadCreated, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testSubscribesCase) run(
	t *testing.T,
) {
	var entries []contribution.Entry
	if !tt.disabled {
		entries = append(entries, subscriber())
	}

	got, err := enabling(t, entries...).Subscribes(context.Background(), tt.id, tt.event)

	require.NoError(t, err)
	assert.Equal(t, tt.want, got)
}

func TestSubscribingIsTheEnabledExtensions(t *testing.T) {
	held := enabling(t, subscriber())

	assert.Equal(t, []domainextension.ID{"alpha"}, held.Subscribing())
}
