package terminal_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

func TestDefaultLimits(t *testing.T) {
	tests := []struct {
		name string
		want terminal.Limits
	}{
		{
			name: "documented defaults",
			want: terminal.Limits{
				SoftPerOwner:    10,
				MaxSessions:     100,
				MaxModelBytes:   256 << 20,
				MaintenanceTick: 10 * time.Second,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { assert.Equal(t, tt.want, terminal.DefaultLimits()) })
	}
}

func TestStoreConstructors(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name string
		run  func(t *testing.T) int
		want int
	}{
		{
			name: "profiles",
			run: func(t *testing.T) int {
				store := terminal.NewStoreProfiles(newMemRows(profileKey))
				_, err := store.Create(ctx, terminal.StoreProfile{Name: "Build"})
				require.NoError(t, err)
				list, err := store.List(ctx)
				require.NoError(t, err)
				return len(list)
			},
			want: 1,
		},
		{
			name: "themes",
			run: func(t *testing.T) int {
				store := terminal.NewStoreThemes(newMemRows(themeKey))
				require.NoError(t, store.Set(ctx, terminal.StoreTheme{Background: "#000"}))
				_, ok, err := store.Get(ctx)
				require.NoError(t, err)
				require.True(t, ok)
				return 1
			},
			want: 1,
		},
		{
			name: "sessions",
			run: func(t *testing.T) int {
				store := terminal.NewStoreSessions(newMemRows(sessionKey), time.Now)
				require.NoError(t, store.Save(ctx, terminal.StoreSession{ID: "s"}))
				list, err := store.List(ctx)
				require.NoError(t, err)
				return len(list)
			},
			want: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { assert.Equal(t, tt.want, tt.run(t)) })
	}
}
