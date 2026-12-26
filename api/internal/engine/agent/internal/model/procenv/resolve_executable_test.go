package procenv_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/procenv"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResolveExecutable_AbsolutePathIsUsedVerbatim(t *testing.T) {
	path := filepath.Join(t.TempDir(), "claude")

	assert.Equal(t, path, procenv.ResolveExecutable(path, nil, fallbackToMarker))
}

func TestResolveExecutable_SearchesTheChildPathSkippingDirectoriesAndNonExecutables(t *testing.T) {
	shadow := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(shadow, "fakecli"), 0o700))
	plain := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(plain, "fakecli"), nil, 0o600))
	real := t.TempDir()
	target := filepath.Join(real, "fakecli")
	require.NoError(t, os.WriteFile(target, []byte("#!/bin/sh\n"), 0o700))
	tests := []struct {
		name string
		path string
	}{
		{name: "single directory", path: real},
		{name: "skips shadows", path: strings.Join([]string{shadow, plain, real}, string(filepath.ListSeparator))},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, target, procenv.ResolveExecutable("fakecli", []string{"PATH=" + tc.path}, fallbackToMarker))
		})
	}
}

func TestResolveExecutable_FallsBackToTheWellKnownDirectories(t *testing.T) {
	tests := []struct {
		name    string
		environ []string
	}{
		{name: "no PATH in the child environment"},
		{name: "nothing on the child PATH", environ: []string{"PATH=" + t.TempDir()}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, "fallback/definitely-not-installed-cli", procenv.ResolveExecutable("definitely-not-installed-cli", tc.environ, fallbackToMarker))
		})
	}
}

func fallbackToMarker(name string) string { return "fallback/" + name }
