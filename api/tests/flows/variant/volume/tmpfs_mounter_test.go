package volume_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	domainmount "github.com/char2cs/crowbar/api/tests/flows/fault/mount"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/boom"
	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
	"github.com/char2cs/crowbar/api/tests/flows/variant/volume"
)

type commandLog struct {
	calls  [][]string
	output string
	err    error
}

func (c *commandLog) run(
	_ context.Context,
	args ...string,
) (
	[]byte,
	error,
) {
	c.calls = append(c.calls, args)
	return []byte(c.output), c.err
}

func TestTmpfsMounterMountsASizedVolumeAndReleasesIt(t *testing.T) {
	mount, unmount := &commandLog{}, &commandLog{}
	mounter := volume.NewTmpfsMounter(1<<20, mount.run, unmount.run)
	release, err := mounter.Mount(context.Background(), "/scratch/flow-1")
	require.NoError(t, err)
	require.Equal(t, [][]string{{"-t", "tmpfs", "-o", "size=1048576", "tmpfs", "/scratch/flow-1"}}, mount.calls)
	require.NoError(t, release(context.Background()))
	require.Equal(t, [][]string{{"/scratch/flow-1"}}, unmount.calls)
}

func TestTmpfsMounterFailures(t *testing.T) {
	tests := []struct {
		name     string
		output   string
		skipped  bool
		wantSent error
	}{
		{name: "not permitted skips", output: "mount: permission denied", skipped: true, wantSent: domainmount.ErrMountDenied},
		{name: "other failure fails", output: "no such device", wantSent: boom.Err},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mount := &commandLog{output: tc.output, err: boom.Err}
			_, err := volume.NewTmpfsMounter(1, mount.run, (&commandLog{}).run).Mount(context.Background(), "/d")
			require.ErrorIs(t, err, boom.Err)
			require.Equal(t, tc.skipped, errors.Is(err, verdict.ErrSkipped))
			require.ErrorIs(t, err, tc.wantSent)
		})
	}
}
