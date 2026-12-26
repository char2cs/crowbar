package site_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/render/site"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/testutil"

	"github.com/stretchr/testify/require"
)

func TestSpawnSiteResolve(t *testing.T) {
	home := t.TempDir()
	work := t.TempDir()
	resolved, evalErr := filepath.EvalSymlinks(work)
	require.NoError(t, evalErr)
	tests := []struct {
		name    string
		record  modelrecord.Record
		dirsErr error
		want    string
		wantErr bool
	}{
		{name: "resolves the workdir", record: modelrecord.Record{ID: "t1", Cwd: work}, want: resolved},
		{name: "no working directory", record: modelrecord.Record{ID: "t1"}, wantErr: true},
		{name: "cannot create the runner dir", record: modelrecord.Record{ID: "t1", Cwd: work}, dirsErr: errors.New("x"), wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dirs := &site.FakeDirs{Err: tc.dirsErr}
			resolved, err := site.NewSite(home, dirs, site.FakePaths{}).Resolve(tc.record, "r1", "claude")
			require.Equal(t, tc.wantErr, err != nil)
			require.Equal(t, tc.want, resolved.WorkDir)
		})
	}
}

func TestSpawnSiteResolveRefusesAFolderTheAgentCannotStartIn(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "file")
	require.NoError(t, os.WriteFile(file, nil, 0o600))
	gone := filepath.Join(root, "gone")
	tests := []struct {
		name string
		cwd  string
		want string
	}{
		{name: "removed folder", cwd: gone, want: "This thread’s folder no longer exists: " + gone},
		{name: "a file took its place", cwd: file, want: "This thread’s folder no longer exists: " + file},
		{name: "under a file", cwd: filepath.Join(file, "in"), want: "This thread’s folder no longer exists: " + filepath.Join(file, "in")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dirs := &site.FakeDirs{}
			_, err := site.NewSite(root, dirs, site.FakePaths{}).Resolve(modelrecord.Record{ID: "t1", Cwd: tc.cwd}, "r1", "claude")
			require.Error(t, err)
			require.Equal(t, problem.Problem{Code: problem.AgentNotStarted, Message: tc.want}, problem.Of(err))
			require.Empty(t, dirs.Created)
		})
	}
}

func TestSpawnSiteResolveRefusesAFolderWithoutPermission(t *testing.T) {
	testutil.RequirePermissionEnforcement(t)
	locked := filepath.Join(t.TempDir(), "locked")
	require.NoError(t, os.Mkdir(locked, 0o000))
	t.Cleanup(func() { require.NoError(t, os.Chmod(locked, 0o700)) })

	_, err := site.NewSite(t.TempDir(), &site.FakeDirs{}, site.FakePaths{}).
		Resolve(modelrecord.Record{ID: "t1", Cwd: locked}, "r1", "claude")

	require.Error(t, err)
	require.Equal(t, "Crowbar doesn’t have permission to open this thread’s folder: "+locked, problem.Of(err).Message)
}
