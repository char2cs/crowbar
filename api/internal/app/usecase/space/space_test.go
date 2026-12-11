package space_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/usecase/space"
)

func TestEveryMethodRefusesAnEmptyIDBeforeCallingAnyone(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	tests := []struct {
		name string
		call func(r rig) error
	}{
		{"get", func(r rig) error { _, err := r.Get(ctx, " "); return err }},
		{"create", func(r rig) error { _, err := r.Create(ctx, "", "Work", "/work"); return err }},
		{"rename", func(r rig) error { _, err := r.Rename(ctx, "", "Work"); return err }},
		{"reorder", func(r rig) error { _, err := r.Reorder(ctx, "", 1); return err }},
		{"set image", func(r rig) error { _, err := r.SetImage(ctx, ""); return err }},
		{"set emoji", func(r rig) error { _, err := r.SetEmoji(ctx, "", "x"); return err }},
		{"clear icon", func(r rig) error { _, err := r.ClearIcon(ctx, ""); return err }},
		{"delete", func(r rig) error { return r.Delete(ctx, "") }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			w := seeded("a")

			err := tc.call(newRig(t, w))

			require.ErrorIs(t, err, space.ErrIDEmpty)
			assert.Empty(t, w.deleted)
			assert.Zero(t, w.creates)
		})
	}
}
