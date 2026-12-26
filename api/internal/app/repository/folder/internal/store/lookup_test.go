package store_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

func TestLookup_FindsASpaceItsFolderAndItsThread(t *testing.T) {
	ctx := context.Background()
	look := store.NewLookup(placedFixture(t).Store)
	tests := []struct {
		name    string
		find    func() error
		wantErr error
	}{
		{"a known space", func() error { _, err := look.OfSpace(ctx, TestSpace); return err }, nil},
		{"a placed folder", func() error { _, err := look.OfFolder(ctx, "holder"); return err }, nil},
		{"an unknown folder", func() error { _, err := look.OfFolder(ctx, "ghost"); return err }, store.ErrUnknownFolder},
		{"a placed thread", func() error { _, err := look.OfThread(ctx, domainthread.ID("t1")); return err }, nil},
		{"an unplaced thread", func() error { _, err := look.OfThread(ctx, domainthread.ID("ghost")); return err }, store.ErrUnknownThread},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.find(), tc.wantErr)
		})
	}
}
