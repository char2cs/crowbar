package safemode_test

import (
	"os"
	"runtime/debug"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/inflight"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/safemode"
)

func resetCrashOutput(
	t *testing.T,
) {
	t.Helper()
	t.Cleanup(func() {
		require.NoError(t, debug.SetCrashOutput(nil, debug.CrashOptions{}))
	})
}

func TestStartCrashOutputRotatesEachStart(t *testing.T) {
	resetCrashOutput(t)
	root := openRoot(t)
	require.NoError(t, root.WriteFile(safemode.CrashOutputFile, []byte("previous trace"), 0o600))

	require.NoError(t, safemode.StartCrashOutput(root))

	previous, err := root.ReadFile(safemode.CrashOutputFile + ".prev")
	require.NoError(t, err)
	require.Equal(t, "previous trace", string(previous))
	current, err := root.ReadFile(safemode.CrashOutputFile)
	require.NoError(t, err)
	require.Empty(t, current)
}

func TestStartCrashOutputFirstStart(t *testing.T) {
	resetCrashOutput(t)
	root := openRoot(t)

	require.NoError(t, safemode.StartCrashOutput(root))

	_, err := root.Stat(safemode.CrashOutputFile)
	require.NoError(t, err)
	_, err = root.Stat(safemode.CrashOutputFile + ".prev")
	require.ErrorIs(t, err, os.ErrNotExist)
}

func TestStartCrashOutputFailsOnClosedRoot(t *testing.T) {
	require.Error(t, safemode.StartCrashOutput(closedRoot(t)))
}

func TestBlame(t *testing.T) {
	running := inflight.Marker{IDs: []extension.ID{git, other}}
	tests := []struct {
		name   string
		marker inflight.Marker
		crash  string
		expect []extension.ID
	}{
		{
			name:   "wacogo frame",
			marker: running,
			crash:  "goroutine 1:\ngithub.com/partite-ai/wacogo/component.(*Instance).Call",
			expect: []extension.ID{git, other},
		},
		{
			name:   "wazero frame",
			marker: running,
			crash:  "github.com/tetratelabs/wazero/internal/engine.call",
			expect: []extension.ID{git, other},
		},
		{
			name:   "fatal elsewhere",
			marker: running,
			crash:  "fatal error: concurrent map writes\nmain.main()",
		},
		{name: "oom kill leaves no trace", marker: running},
		{
			name:   "clean exit blames nobody",
			marker: inflight.Marker{Clean: true},
			crash:  "github.com/partite-ai/wacogo/component.call",
		},
		{
			name:   "nothing in flight",
			marker: inflight.Marker{},
			crash:  "github.com/partite-ai/wacogo/component.call",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := safemode.Blame(tt.marker, []byte(tt.crash))
			require.ElementsMatch(t, tt.expect, got)
		})
	}
}

func exitBlaming(
	ids ...extension.ID,
) safemode.Exit {
	return safemode.Exit{At: time.Unix(1_000, 0), Blamed: ids}
}

func TestDecide(t *testing.T) {
	tests := []struct {
		name   string
		exits  []safemode.Exit
		expect []extension.ID
	}{
		{name: "no exits"},
		{
			name:  "two exits are not enough",
			exits: []safemode.Exit{exitBlaming(git), exitBlaming(git)},
		},
		{
			name:   "one id blamed in all three",
			exits:  []safemode.Exit{exitBlaming(git), exitBlaming(git), exitBlaming(git)},
			expect: []extension.ID{git},
		},
		{
			name:  "different ids each time",
			exits: []safemode.Exit{exitBlaming(git), exitBlaming(other), exitBlaming(git)},
		},
		{
			name:  "an exit that blamed nobody",
			exits: []safemode.Exit{exitBlaming(git), exitBlaming(), exitBlaming(git)},
		},
		{
			name: "several ids in common are sorted",
			exits: []safemode.Exit{
				exitBlaming(other, git),
				exitBlaming(git, other),
				exitBlaming(other, git, "third"),
			},
			expect: []extension.ID{git, other},
		},
		{
			name: "only the latest three count",
			exits: []safemode.Exit{
				exitBlaming(other),
				exitBlaming(git),
				exitBlaming(git),
				exitBlaming(git),
			},
			expect: []extension.ID{git},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.ElementsMatch(t, tt.expect, safemode.Decide(tt.exits))
		})
	}
}
