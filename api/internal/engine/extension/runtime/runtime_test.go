package runtime_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/memory"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name     string
		cacheDir func(t *testing.T) string
		wantErr  bool
	}{
		{name: "usable cache directory", cacheDir: func(t *testing.T) string { return t.TempDir() }},
		{name: "cache directory under a file", cacheDir: func(t *testing.T) string {
			blocker := filepath.Join(t.TempDir(), "blocker")
			require.NoError(t, os.WriteFile(blocker, nil, 0o600))
			return filepath.Join(blocker, "cache")
		}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			engine, err := runtime.New(ctx, benchConfig(tt.cacheDir(t), memory.GlobalLimit))
			if tt.wantErr {
				require.Error(t, err)
				require.Nil(t, engine)
				return
			}
			require.NoError(t, err)
			require.NoError(t, engine.Close(ctx))
		})
	}
}
