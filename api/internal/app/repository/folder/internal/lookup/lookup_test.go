package lookup_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/fixture"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/lookup"
	"github.com/char2cs/crowbar/api/internal/domain"
)

func TestLookup_FindsASpaceItsFolderAndItsThread(t *testing.T) {
	ctx := context.Background()
	look := fixture.Seeded(t).Lookup()
	tests := []struct {
		name    string
		find    func() error
		wantErr error
	}{
		{"a known space", func() error { _, err := look.OfSpace(ctx, fixture.Space); return err }, nil},
		{"a placed folder", func() error { _, err := look.OfFolder(ctx, fixture.Loose); return err }, nil},
		{"an unknown folder", func() error { _, err := look.OfFolder(ctx, "ghost"); return err }, lookup.ErrUnknownFolder},
		{"a placed thread", func() error { _, err := look.OfThread(ctx, domain.ThreadID("t1")); return err }, nil},
		{"an unplaced thread", func() error { _, err := look.OfThread(ctx, domain.ThreadID("ghost")); return err }, lookup.ErrUnknownThread},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.find(), tc.wantErr)
		})
	}
}
