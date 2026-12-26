package volume_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	domainmount "github.com/char2cs/crowbar/api/tests/flows/fault/mount"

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

func tmpfs(
	mount *commandLog,
	unmount *commandLog,
) func(string, int64) domainmount.Volume {
	return func(
		dir string,
		size int64,
	) domainmount.Volume {
		return domainmount.NewTmpfs(dir, size, mount.run, unmount.run)
	}
}

func TestLimitedMounterMountsASizedVolumeAndReleasesIt(t *testing.T) {
	mount, unmount := &commandLog{}, &commandLog{}
	mounter := volume.NewLimitedMounter(1<<20, tmpfs(mount, unmount))
	release, arm, err := mounter.Mount(context.Background(), "/scratch/flow-1")
	require.NoError(t, err)
	require.Equal(t, [][]string{{"-t", "tmpfs", "-o", "size=1048576,nr_inodes=256", "tmpfs", "/scratch/flow-1"}}, mount.calls)
	arm()
	require.NoError(t, release(context.Background()))
	require.Equal(t, [][]string{{"/scratch/flow-1"}}, unmount.calls)
}

func TestLimitedMounterFailures(t *testing.T) {
	errBoom := errors.New("boom")
	tests := []struct {
		name     string
		output   string
		skipped  bool
		wantSent error
	}{
		{name: "not permitted skips", output: "mount: permission denied", skipped: true, wantSent: domainmount.ErrMountDenied},
		{name: "other failure fails", output: "no such device", wantSent: errBoom},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mount := &commandLog{output: tc.output, err: errBoom}
			_, _, err := volume.NewLimitedMounter(1, tmpfs(mount, &commandLog{})).Mount(context.Background(), "/d")
			require.ErrorIs(t, err, errBoom)
			require.Equal(t, tc.skipped, errors.Is(err, verdict.ErrSkipped))
			require.ErrorIs(t, err, tc.wantSent)
		})
	}
}
