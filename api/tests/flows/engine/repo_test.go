package engine_test

import (
	"context"
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
)

func gitOutput(
	t *testing.T,
	dir string,
	args ...string,
) string {
	t.Helper()
	cmd := exec.CommandContext(context.Background(), "git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	require.NoError(t, err)
	return strings.TrimSpace(string(out))
}

func TestBuildRepo(t *testing.T) {
	tests := []struct {
		name       string
		spec       engine.RepoSpec
		wantOrigin bool
	}{
		{name: "two commits and origin", spec: engine.RepoSpec{Commits: 2, Origin: true}, wantOrigin: true},
		{name: "one commit local", spec: engine.RepoSpec{Commits: 1}},
		{name: "empty", spec: engine.RepoSpec{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo, err := engine.BuildRepo(context.Background(), t.TempDir(), tc.spec)
			require.NoError(t, err)
			require.Equal(t, tc.wantOrigin, repo.Origin != "")
			require.DirExists(t, repo.Path)
		})
	}
}

func TestBuildRepoRejectsBadSpec(t *testing.T) {
	tests := []struct {
		name    string
		spec    engine.RepoSpec
		wantErr error
	}{
		{name: "negative", spec: engine.RepoSpec{Commits: -1}, wantErr: engine.ErrNegativeCommits},
		{name: "origin without commits", spec: engine.RepoSpec{Origin: true}, wantErr: engine.ErrOriginNoCommits},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := engine.BuildRepo(context.Background(), t.TempDir(), tc.spec)
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}
