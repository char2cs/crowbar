package mount_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fault/internal/testkit"

	"github.com/char2cs/crowbar/api/tests/flows/fault/mount"

	"github.com/stretchr/testify/require"
)

const (
	tmpfsBytes = 64 * 1024
	overfill   = 4 * tmpfsBytes
)

type scriptedCommand struct {
	output []byte
	err    error
	seen   [][]string
}

func (c *scriptedCommand) mount(
	_ context.Context,
	args ...string,
) (
	[]byte,
	error,
) {
	c.seen = append(c.seen, append([]string{"mount"}, args...))
	return c.output, c.err
}

func (c *scriptedCommand) unmount(
	_ context.Context,
	args ...string,
) (
	[]byte,
	error,
) {
	c.seen = append(c.seen, append([]string{"umount"}, args...))
	return c.output, c.err
}

func TestTmpfsMountAndUnmount(t *testing.T) {
	cases := []struct {
		name       string
		output     string
		err        error
		wantDenied bool
	}{
		{name: "mounts"},
		{name: "not superuser", output: "mount: /x: must be superuser to use mount.", err: testkit.ErrBoom, wantDenied: true},
		{name: "permission denied", output: "Permission denied", err: testkit.ErrBoom, wantDenied: true},
		{name: "other failure", output: "no such directory", err: testkit.ErrBoom},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			command := &scriptedCommand{output: []byte(tc.output), err: tc.err}
			tmpfs := mount.NewTmpfs("/mnt/home", tmpfsBytes, command.mount, command.unmount)

			mountErr := tmpfs.Mount(context.Background())
			unmountErr := tmpfs.Unmount(context.Background())

			require.Equal(t, tc.err != nil, mountErr != nil)
			require.Equal(t, tc.err != nil, unmountErr != nil)
			require.Equal(t, tc.wantDenied, errors.Is(mountErr, mount.ErrMountDenied))
			require.Equal(t, "/mnt/home", tmpfs.Dir())
			require.Equal(t, [][]string{
				{"mount", "-t", "tmpfs", "-o", "size=65536,nr_inodes=16", "tmpfs", "/mnt/home"},
				{"umount", "/mnt/home"},
			}, command.seen)
		})
	}
}

func TestTmpfsFillsUp(t *testing.T) {
	dir := t.TempDir()
	tmpfs := mount.NewTmpfs(dir, tmpfsBytes, mount.RunMount, mount.RunUnmount)
	err := tmpfs.Mount(context.Background())
	if errors.Is(err, mount.ErrMountDenied) {
		t.Skip("mounting needs privileges this environment does not grant")
	}
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, tmpfs.Unmount(context.Background())) })

	err = os.WriteFile(filepath.Join(dir, "fill"), make([]byte, overfill), testkit.ScratchMode)

	require.ErrorIs(t, err, syscall.ENOSPC)
}
