package registry_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/extui"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

var _ extui.Presence = (*registry.Registry)(nil)

type displayCase struct {
	name     string
	disabled bool
	id       extension.ID
	display  string
	enabled  bool
}

func TestDisplay(t *testing.T) {
	tests := []displayCase{
		{name: "an enabled extension", id: "alpha", display: "Alpha", enabled: true},
		{name: "a disabled extension", disabled: true, id: "alpha", display: "Alpha"},
		{name: "an unknown extension", id: "ghost"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c displayCase) check(t *testing.T) {
	ctx := context.Background()
	reg := registry.New(newBackend(), newShelf(), newBackend())
	installed(ctx, t, reg, named(offer("alpha"), "Alpha"))
	if !c.disabled {
		require.NoError(t, reg.Enable(ctx, "alpha"))
	}

	name, enabled := reg.Display(c.id)

	assert.Equal(t, c.display, name)
	assert.Equal(t, c.enabled, enabled)
}
