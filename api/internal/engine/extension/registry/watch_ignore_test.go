package registry_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

var _ delivery.WatchOwners = (*registry.Registry)(nil)

type watchIgnoreCase struct {
	name       string
	disabled   bool
	owner      string
	globs      []string
	subscribed bool
}

func TestWatchIgnore(t *testing.T) {
	tests := []watchIgnoreCase{
		{name: "an owner subscribed to fs.changed", owner: "git", globs: []string{".git/objects/**", ".git/logs/**"}, subscribed: true},
		{name: "a disabled owner", disabled: true, owner: "git"},
		{name: "an unknown owner", owner: "other"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c watchIgnoreCase) check(t *testing.T) {
	e := newEnrolment(t)
	require.NoError(t, e.enroll("1.0.0"))
	if c.disabled {
		require.NoError(t, e.registry.Disable(context.Background(), gitID))
	}

	globs, subscribed := e.registry.WatchIgnore(c.owner)

	assert.Equal(t, c.globs, globs)
	assert.Equal(t, c.subscribed, subscribed)
}
