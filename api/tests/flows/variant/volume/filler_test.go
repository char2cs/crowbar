package volume_test

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/variant/volume"
)

type smallDisk struct {
	bytes   int
	entries int
	failure error
}

type smallFile struct {
	disk *smallDisk
}

func (d *smallDisk) create(
	name string,
) (
	io.WriteCloser,
	error,
) {
	if d.entries == 0 {
		return nil, &os.PathError{Op: "open", Path: name, Err: d.failure}
	}
	d.entries--
	return smallFile{disk: d}, nil
}

func (f smallFile) Write(
	chunk []byte,
) (
	int,
	error,
) {
	if len(chunk) > f.disk.bytes {
		return 0, f.disk.failure
	}
	f.disk.bytes -= len(chunk)
	return len(chunk), nil
}

func (smallFile) Close() error {
	return nil
}

func TestFillLeavesNoBlockAndNoEntry(t *testing.T) {
	errBoom := errors.New("boom")
	tests := []struct {
		name    string
		failure error
		wantErr error
	}{
		{name: "a full disk ends the filling", failure: syscall.ENOSPC},
		{name: "any other failure is reported", failure: errBoom, wantErr: errBoom},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			disk := &smallDisk{bytes: 3<<20 + 5<<10, entries: 4, failure: tc.failure}
			filler := volume.NewFiller(dir, disk.create)

			require.ErrorIs(t, filler.Fill(), tc.wantErr)

			if tc.wantErr == nil {
				require.Less(t, disk.bytes, 4<<10)
				require.Zero(t, disk.entries)
			}
			require.NoError(t, filler.Free())
			left, err := os.ReadDir(dir)
			require.NoError(t, err)
			require.Empty(t, left)
		})
	}
}

func TestCreateFileCreatesTheNamedFile(t *testing.T) {
	name := filepath.Join(t.TempDir(), "blocks")

	file, err := volume.CreateFile(name)

	require.NoError(t, err)
	require.NoError(t, file.Close())
	require.FileExists(t, name)
}
