package registry_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/slot"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

var _ slot.Extensions = (*registry.Registry)(nil)

func footerSlot() []string {
	return []string{"new-thread.footer"}
}

type footersCase struct {
	name   string
	slots  map[domain.ExtensionID][]string
	enable []domain.ExtensionID
	want   []domain.ExtensionID
}

func TestFooters(t *testing.T) {
	tests := []footersCase{
		{
			name:   "enabled extensions declaring the slot in enable order",
			slots:  map[domain.ExtensionID][]string{"alpha": footerSlot(), "beta": footerSlot()},
			enable: []domain.ExtensionID{"beta", "alpha"},
			want:   []domain.ExtensionID{"beta", "alpha"},
		},
		{
			name:   "an extension without the slot",
			slots:  map[domain.ExtensionID][]string{"alpha": nil, "beta": footerSlot()},
			enable: []domain.ExtensionID{"alpha", "beta"},
			want:   []domain.ExtensionID{"beta"},
		},
		{
			name:  "a disabled extension declaring the slot",
			slots: map[domain.ExtensionID][]string{"alpha": footerSlot()},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c footersCase) check(t *testing.T) {
	ctx := context.Background()
	reg := registry.New(newBackend(), newShelf(), newBackend())
	for id, slots := range c.slots {
		given := offer(id)
		given.Entry.Contributions.Slots = slots
		installed(ctx, t, reg, given)
	}
	enableAll(ctx, t, reg, c.enable)

	got, err := reg.Footers(ctx)

	require.NoError(t, err)
	assert.Equal(t, c.want, got)
}
