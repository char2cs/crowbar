package site_test

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/render/site"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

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
			resolved, err := site.NewSpawnSite(home, dirs, site.FakePaths{}).Resolve(tc.record, "r1", "claude")
			require.Equal(t, tc.wantErr, err != nil)
			require.Equal(t, tc.want, resolved.WorkDir)
		})
	}
}
