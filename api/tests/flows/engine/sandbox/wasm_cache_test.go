package sandbox_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"

	"github.com/stretchr/testify/require"
)

func TestAdoptWasmCache(t *testing.T) {
	warm := sandbox.Home{Crowbar: t.TempDir()}
	compiled := filepath.Join("cache", "wasm", "native", "wazero", "module")
	require.NoError(t, os.MkdirAll(filepath.Dir(filepath.Join(warm.Crowbar, compiled)), sandbox.DirMode))
	require.NoError(t, os.WriteFile(filepath.Join(warm.Crowbar, compiled), []byte("native"), 0o600))
	fresh := sandbox.Home{Crowbar: t.TempDir()}

	require.NoError(t, fresh.AdoptWasmCache(warm))

	adopted := filepath.Join(fresh.Crowbar, compiled)
	got, err := os.ReadFile(adopted)
	require.NoError(t, err)
	require.Equal(t, "native", string(got))
	replacement := adopted + ".tmp"
	require.NoError(t, os.WriteFile(replacement, []byte("another"), 0o600))
	require.NoError(t, os.Rename(replacement, adopted))
	kept, err := os.ReadFile(filepath.Join(warm.Crowbar, compiled))
	require.NoError(t, err)
	require.Equal(t, "native", string(kept))
}

func TestAdoptWasmCacheOfAHomeThatCompiledNothing(t *testing.T) {
	fresh := sandbox.Home{Crowbar: t.TempDir()}

	require.NoError(t, fresh.AdoptWasmCache(sandbox.Home{Crowbar: t.TempDir()}))
}
