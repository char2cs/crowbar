package lifecycle_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	threadrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

type fakePaths struct{}

func (fakePaths) AttachmentsDir(
	home string,
	threadID string,
) string {
	return filepath.Join(home, "attachments", threadID)
}

func (fakePaths) RelayDir(
	home string,
	threadID string,
) string {
	return filepath.Join(home, "relay", threadID)
}

func (fakePaths) RunnerDir(
	home string,
	threadID string,
	runnerID string,
	provider string,
) string {
	return filepath.Join(home, "runners", threadID, runnerID, provider)
}

type fakeDirs struct {
	created []string
	reaped  []string
	err     error
}

func (d *fakeDirs) Create(
	dir string,
) error {
	d.created = append(d.created, dir)
	return d.err
}

func (d *fakeDirs) Reap(
	_ context.Context,
	_ string,
	dir string,
) {
	d.reaped = append(d.reaped, dir)
}

func TestSpawnSiteResolve(t *testing.T) {
	home := t.TempDir()
	work := t.TempDir()
	resolved, evalErr := filepath.EvalSymlinks(work)
	require.NoError(t, evalErr)
	tests := []struct {
		name    string
		record  threadrecord.Record
		dirsErr error
		want    string
		wantErr bool
	}{
		{name: "resolves the workdir", record: threadrecord.Record{ID: "t1", Cwd: work}, want: resolved},
		{name: "no working directory", record: threadrecord.Record{ID: "t1"}, wantErr: true},
		{name: "cannot create the runner dir", record: threadrecord.Record{ID: "t1", Cwd: work}, dirsErr: errors.New("x"), wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dirs := &fakeDirs{err: tc.dirsErr}
			site, err := lifecycle.NewSpawnSite(home, dirs, fakePaths{}).Resolve(tc.record, "r1", "claude")
			require.Equal(t, tc.wantErr, err != nil)
			require.Equal(t, tc.want, site.WorkDir)
		})
	}
}
