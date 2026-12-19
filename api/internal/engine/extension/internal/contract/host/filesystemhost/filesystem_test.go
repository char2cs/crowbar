package filesystemhost_test

import (
	"math"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/filesystemhost"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func TestFsImportReadsAndWritesInsideTheSpace(t *testing.T) {
	h := NewHarness(t, http.DefaultClient, memoryVault{})
	files := h.Files(grantBook{CapabilityReadWrite: nil})
	dir := filepath.Join(h.Space, "dir")
	file := filepath.Join(dir, "a.txt")
	moved := filepath.Join(dir, "b.txt")

	made, err := files.Mkdir(h.Ctx(), dir)
	requireDone(t, made, err)
	written, err := files.Write(h.Ctx(), file, []byte("hello world"))
	requireDone(t, written, err)
	read, err := files.Read(h.Ctx(), file, 6, 5)
	require.NoError(t, err)
	require.Equal(t, runtime.Result[[]uint8, runtime.Error]{Ok: []byte("world")}, read)
	renamed, err := files.Rename(h.Ctx(), file, moved)
	requireDone(t, renamed, err)
	removed, err := files.Remove(h.Ctx(), dir, runtime.FsDepthTree)
	requireDone(t, removed, err)
	_, statErr := os.Stat(dir)
	require.ErrorIs(t, statErr, os.ErrNotExist)
}

func requireDone(
	t *testing.T,
	result runtime.Result[runtime.Unit, runtime.Error],
	err error,
) {
	t.Helper()
	require.NoError(t, err)
	require.False(t, result.Failed)
}

func TestFsImportRequiresTheRightGrantPerOperation(t *testing.T) {
	tests := []struct {
		name       string
		grants     grantBook
		call       func(h *harness, files filesystemhost.Filesystem) runtime.Error
		want       runtime.Error
		wantLeases int
	}{
		{name: "read with fs:read", grants: grantBook{capabilityRead: nil}, call: statSpace},
		{name: "read with fs:read-write", grants: grantBook{CapabilityReadWrite: nil}, call: statSpace},
		{name: "read waits for approval", grants: grantBook{capabilityRead: NeedsApproval(capabilityRead)}, call: statSpace, want: NeedsApprovalWire(capabilityRead), wantLeases: 1},
		{name: "write refuses fs:read", grants: grantBook{capabilityRead: nil}, call: mkdirInSpace, want: Refused(NotListed)},
		{name: "write waits for approval", grants: grantBook{CapabilityReadWrite: NeedsApproval(CapabilityReadWrite)}, call: mkdirInSpace, want: NeedsApprovalWire(CapabilityReadWrite), wantLeases: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := NewHarness(t, http.DefaultClient, memoryVault{})

			got := tt.call(h, h.Files(tt.grants))

			require.Equal(t, tt.want, got)
			require.Len(t, h.Leases.Traces, tt.wantLeases)
		})
	}
}

func TestFsImportRefusesOutsideTheRoots(t *testing.T) {
	h := NewHarness(t, http.DefaultClient, memoryVault{})
	files := h.Files(grantBook{CapabilityReadWrite: nil})
	outside := filepath.Join(h.Home, "outside.txt")

	result, err := files.Write(h.Ctx(), outside, []byte("x"))

	require.NoError(t, err)
	require.True(t, result.Failed)
	require.IsType(t, runtime.ErrorDenied{}, result.Err)
	_, statErr := os.Stat(outside)
	require.ErrorIs(t, statErr, os.ErrNotExist)
}

func TestFsImportReachesAllocatedDirectories(t *testing.T) {
	allocated := t.TempDir()
	h := NewHarness(t, http.DefaultClient, memoryVault{})
	files := h.Files(grantBook{CapabilityReadWrite: nil}, allocated)

	result, err := files.Write(h.Ctx(), filepath.Join(allocated, "a.txt"), []byte("x"))

	require.NoError(t, err)
	require.False(t, result.Failed)
}

func TestFsImportReadRefusesAnOffsetBeyondTheRange(t *testing.T) {
	h := NewHarness(t, http.DefaultClient, memoryVault{})
	files := h.Files(grantBook{capabilityRead: nil})

	result, err := files.Read(h.Ctx(), h.Space, math.MaxUint64, 1)

	require.NoError(t, err)
	require.Equal(t, runtime.ErrorInvalid{Value: "offset is out of range"}, result.Err)
}

func TestFsImportRemoveRefusesAnUnknownDepth(t *testing.T) {
	h := NewHarness(t, http.DefaultClient, memoryVault{})
	files := h.Files(grantBook{CapabilityReadWrite: nil})

	result, err := files.Remove(h.Ctx(), filepath.Join(h.Space, "x"), runtime.FsDepth(7))

	require.NoError(t, err)
	require.True(t, result.Failed)
	require.IsType(t, runtime.ErrorInvalid{}, result.Err)
}

const (
	capabilityRead = "fs:read"
)

func statSpace(
	h *harness,
	files filesystemhost.Filesystem,
) (
	failure runtime.Error,
) {
	result, _ := files.Stat(h.Ctx(), h.Space)
	return result.Err
}

func mkdirInSpace(
	h *harness,
	files filesystemhost.Filesystem,
) (
	failure runtime.Error,
) {
	result, _ := files.Mkdir(h.Ctx(), filepath.Join(h.Space, "made"))
	return result.Err
}
