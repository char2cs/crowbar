package binpath

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGit_RunsTheSameGitAsPath(t *testing.T) {
	want, err := exec.CommandContext(t.Context(), "git", "--version").Output()
	if err != nil {
		t.Skip("no git on PATH")
	}
	got, err := exec.CommandContext(t.Context(), Git(), "--version").Output()
	require.NoError(t, err, "the resolved git must run")

	assert.Equal(t, strings.TrimSpace(string(want)), strings.TrimSpace(string(got)))
}

func TestGit_ResolutionIsCachedUntilInvalidated(t *testing.T) {
	InvalidateGit()
	t.Cleanup(InvalidateGit)
	gitResolver.found[gitName] = "cached"

	assert.Equal(t, "cached", Git())

	InvalidateGit()

	assert.NotEqual(t, "cached", Git())
}

func TestRecoverGit(t *testing.T) {
	t.Cleanup(InvalidateGit)
	tests := []struct {
		name  string
		stale string
		want  bool
	}{
		{"nothing resolved yet", "", false},
		{"still executable", "/bin/sh", false},
		{"vanished path re-resolves", "/nonexistent/dir/git", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			seedGit(tt.stale)

			assert.Equal(t, tt.want, RecoverGit())
		})
	}
}

func seedGit(
	stale string,
) {
	InvalidateGit()
	if stale == "" {
		return
	}
	gitResolver.found[gitName] = stale
}
