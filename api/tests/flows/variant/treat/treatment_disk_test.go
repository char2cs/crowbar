package treat_test

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/fakerig"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/playbook"
	"github.com/char2cs/crowbar/api/tests/flows/variant/play"
	"github.com/char2cs/crowbar/api/tests/flows/variant/stage"
	"github.com/char2cs/crowbar/api/tests/flows/variant/treat"
	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
)

type fullDisk struct {
	rig    *fakerig.Rig
	during func()
}

func (d fullDisk) Fill() error {
	err := d.rig.Fill()
	d.during()
	return err
}

func (d fullDisk) Free() error {
	return d.rig.Free()
}

type diskRig struct {
	*fakerig.Rig
	disk func(*fakerig.Rig) *fullDisk
}

func (r diskRig) Open(
	ctx context.Context,
	job verdict.Job,
) (
	stage.Session,
	error,
) {
	session, err := r.Rig.Open(ctx, job)
	session.Disk = nil
	if disk := r.disk(r.Rig); disk != nil {
		session.Disk = disk
	}
	return session, err
}

func TestDiskFullRefusesTheFirstWriteThenRunsTheScenario(t *testing.T) {
	steps := []script.Step{playbook.Post("first"), playbook.Post("second")}
	spaces := client.Response{Status: http.StatusOK, Body: []byte(`{"data":[{"id":"s2"}]}`)}
	errBoom := errors.New("boom")
	tests := []struct {
		name    string
		during  func(rig *fakerig.Rig, root string)
		failOn  string
		noDisk  bool
		wantErr error
		writes  int
	}{
		{name: "a refused write is retried once the space is freed", writes: 3},
		{
			name:    "a write that succeeds on a full disk",
			during:  func(rig *fakerig.Rig, _ string) { rig.Status = http.StatusOK },
			wantErr: treat.ErrWroteOnFull,
			writes:  1,
		},
		{
			name:    "a tree that changed",
			during:  func(rig *fakerig.Rig, _ string) { rig.Replies["/space.list"] = spaces },
			wantErr: treat.ErrHalfOfAWrite,
			writes:  1,
		},
		{
			name: "a file left behind",
			during: func(_ *fakerig.Rig, root string) {
				require.NoError(t, os.WriteFile(filepath.Join(root, "half"), nil, 0o600))
			},
			wantErr: treat.ErrHalfOfAWrite,
			writes:  1,
		},
		{name: "the volume cannot be filled", failOn: "fill", wantErr: errBoom},
		{name: "the volume cannot be freed", failOn: "free", wantErr: errBoom, writes: 1},
		{name: "no volume", noDisk: true, wantErr: treat.ErrNoDisk},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rig := fakerig.New()
			rig.Root = t.TempDir()
			require.NoError(t, os.WriteFile(filepath.Join(rig.Root, "README.md"), []byte("x"), 0o600))
			if tc.failOn != "" {
				rig.FailOn[tc.failOn] = errBoom
			}
			provisioner := diskRig{Rig: rig, disk: func(r *fakerig.Rig) *fullDisk {
				if tc.noDisk {
					return nil
				}
				return &fullDisk{rig: r, during: func() {
					if tc.during != nil {
						tc.during(r, r.Root)
					}
				}}
			}}
			job := playbook.Job(condition.VariantDiskFull, steps, []script.Check{{Stream: "done"}})

			err := play.NewActor(daemon.V1, provisioner).Execute(context.Background(), job)

			require.ErrorIs(t, err, tc.wantErr)
			writes := 0
			for _, op := range rig.Ops() {
				if op == "do:/first" || op == "do:/second" {
					writes++
				}
			}
			require.Equal(t, tc.writes, writes)
		})
	}
}
