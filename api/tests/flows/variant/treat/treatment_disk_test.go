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
	during func(rig *fakerig.Rig) error
}

func (d fullDisk) Fill() error {
	err := d.rig.Fill()
	if d.during == nil {
		return err
	}
	return errors.Join(err, d.during(d.rig))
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

func accepting(
	rig *fakerig.Rig,
) error {
	rig.Status = http.StatusOK
	return nil
}

func misanswering(
	rig *fakerig.Rig,
) error {
	rig.Status = http.StatusOK
	rig.Body = `{"data":{"id":"y"}}`
	return nil
}

func leavingAFolder(
	rig *fakerig.Rig,
) error {
	return os.Mkdir(filepath.Join(rig.Root, "half"), 0o700)
}

func regrowing(
	rig *fakerig.Rig,
) error {
	rig.Replies["/space.list"] = client.Response{Status: http.StatusOK, Body: []byte(`{"data":[{"id":"s2"}]}`)}
	return nil
}

func leavingAFile(
	rig *fakerig.Rig,
) error {
	return os.WriteFile(filepath.Join(rig.Root, "half"), nil, 0o600)
}

func filledBy(
	during func(rig *fakerig.Rig) error,
) func(*fakerig.Rig) *fullDisk {
	return func(
		rig *fakerig.Rig,
	) *fullDisk {
		return &fullDisk{rig: rig, during: during}
	}
}

func chosen(
	disk func(*fakerig.Rig) *fullDisk,
	during func(rig *fakerig.Rig) error,
) func(*fakerig.Rig) *fullDisk {
	if disk != nil {
		return disk
	}
	return filledBy(during)
}

func noVolume(
	*fakerig.Rig,
) *fullDisk {
	return nil
}

func writesIn(
	ops []string,
) (
	writes int,
) {
	for _, op := range ops {
		if op == "do:/first" || op == "do:/second" {
			writes++
		}
	}
	return writes
}

func seededRig(
	t *testing.T,
) *fakerig.Rig {
	t.Helper()
	rig := fakerig.New()
	rig.Root = t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(rig.Root, "README.md"), []byte("x"), 0o600))
	return rig
}

func expecting(
	steps []script.Step,
	expect map[string]any,
) []script.Step {
	first := *steps[0].Post
	first.Expect = expect
	return []script.Step{{Post: &first}, steps[1]}
}

func TestDiskFullRefusesTheFirstWriteThenRunsTheScenario(t *testing.T) {
	steps := []script.Step{playbook.Post("first"), playbook.Post("second")}
	errBoom := errors.New("boom")
	tests := []struct {
		name    string
		during  func(rig *fakerig.Rig) error
		failOn  string
		disk    func(*fakerig.Rig) *fullDisk
		wantErr error
		writes  int
		expect  map[string]any
		steps   []script.Step
	}{
		{name: "a refused write is retried once the space is freed", writes: 3},
		{
			name:    "a write that succeeds on a full disk",
			during:  accepting,
			wantErr: treat.ErrWroteOnFull,
			writes:  1,
		},
		{
			name:    "a success with the wrong body is not a refusal",
			during:  misanswering,
			wantErr: treat.ErrWroteOnFull,
			writes:  1,
			expect:  map[string]any{"/id": "x"},
		},
		{
			name:    "a folder left behind",
			during:  leavingAFolder,
			wantErr: treat.ErrHalfOfAWrite,
			writes:  1,
		},
		{
			name:    "a tree that changed",
			during:  regrowing,
			wantErr: treat.ErrHalfOfAWrite,
			writes:  1,
		},
		{
			name:    "a file left behind",
			during:  leavingAFile,
			wantErr: treat.ErrHalfOfAWrite,
			writes:  1,
		},
		{name: "the volume cannot be filled", failOn: "fill", wantErr: errBoom},
		{name: "the volume cannot be freed", failOn: "free", wantErr: errBoom, writes: 1},
		{name: "no volume", disk: noVolume, wantErr: treat.ErrNoDisk},
		{name: "a flow that writes nothing", steps: []script.Step{{Key: "k"}}, wantErr: treat.ErrNeverFilled},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rig := seededRig(t)
			rig.FailOn[tc.failOn] = errBoom
			provisioner := diskRig{Rig: rig, disk: chosen(tc.disk, tc.during)}
			job := playbook.Job(condition.VariantDiskFull, stepsOr(tc.steps, expecting(steps, tc.expect)), []script.Check{{Stream: "done"}})

			err := play.NewActor(daemon.V1, provisioner).Execute(context.Background(), job)

			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.writes, writesIn(rig.Ops()))
		})
	}
}
