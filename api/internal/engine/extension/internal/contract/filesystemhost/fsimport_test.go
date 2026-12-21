package filesystemhost_test

import (
	"math"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/filesystemhost"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witfs "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/fs"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func (h *harness) files(
	grants grantBook,
	allocated ...string,
) (
	files *filesystemhost.Fsimport,
) {
	return filesystemhost.NewFsimport(h.gate(grants), h.roots(allocated...), h.broker)
}

func TestFsImportReadsAndWritesInsideTheSpace(t *testing.T) {
	h := newHarness(t, http.DefaultClient, memoryVault{})
	files := h.files(grantBook{capabilityReadWrite: nil})
	dir := filepath.Join(h.space, "dir")
	file := filepath.Join(dir, "a.txt")
	moved := filepath.Join(dir, "b.txt")

	made, err := files.Mkdir(h.ctx(), dir)
	requireDone(t, made, err)
	written, err := files.Write(h.ctx(), file, []byte("hello world"))
	requireDone(t, written, err)
	read, err := files.Read(h.ctx(), file, 6, 5)
	require.NoError(t, err)
	require.Equal(t, witabi.Result[[]uint8, wittypes.Error]{Ok: []byte("world")}, read)
	renamed, err := files.Rename(h.ctx(), file, moved)
	requireDone(t, renamed, err)
	removed, err := files.Remove(h.ctx(), dir, witfs.DepthTree)
	requireDone(t, removed, err)
	_, statErr := os.Stat(dir)
	require.ErrorIs(t, statErr, os.ErrNotExist)
}

func requireDone(
	t *testing.T,
	result witabi.Result[witabi.Unit, wittypes.Error],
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
		call       func(h *harness, files *filesystemhost.Fsimport) wittypes.Error
		want       wittypes.Error
		wantLeases int
	}{
		{name: "read with fs:read", grants: grantBook{capabilityRead: nil}, call: statSpace},
		{name: "read with fs:read-write", grants: grantBook{capabilityReadWrite: nil}, call: statSpace},
		{name: "read waits for approval", grants: grantBook{capabilityRead: needsApproval(capabilityRead)}, call: statSpace, want: needsApprovalWire(capabilityRead), wantLeases: 1},
		{name: "write refuses fs:read", grants: grantBook{capabilityRead: nil}, call: mkdirInSpace, want: refused(notListed)},
		{name: "write waits for approval", grants: grantBook{capabilityReadWrite: needsApproval(capabilityReadWrite)}, call: mkdirInSpace, want: needsApprovalWire(capabilityReadWrite), wantLeases: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newHarness(t, http.DefaultClient, memoryVault{})

			got := tt.call(h, h.files(tt.grants))

			require.Equal(t, tt.want, got)
			require.Len(t, h.leases.traces, tt.wantLeases)
		})
	}
}

func TestFsImportRefusesOutsideTheRoots(t *testing.T) {
	h := newHarness(t, http.DefaultClient, memoryVault{})
	files := h.files(grantBook{capabilityReadWrite: nil})
	outside := filepath.Join(h.home, "outside.txt")

	result, err := files.Write(h.ctx(), outside, []byte("x"))

	require.NoError(t, err)
	require.True(t, result.Failed)
	require.IsType(t, wittypes.ErrorDenied{}, result.Err)
	_, statErr := os.Stat(outside)
	require.ErrorIs(t, statErr, os.ErrNotExist)
}

func TestFsImportReachesAllocatedDirectories(t *testing.T) {
	allocated := t.TempDir()
	h := newHarness(t, http.DefaultClient, memoryVault{})
	files := h.files(grantBook{capabilityReadWrite: nil}, allocated)

	result, err := files.Write(h.ctx(), filepath.Join(allocated, "a.txt"), []byte("x"))

	require.NoError(t, err)
	require.False(t, result.Failed)
}

func TestFsImportReadRefusesAnOffsetBeyondTheRange(t *testing.T) {
	h := newHarness(t, http.DefaultClient, memoryVault{})
	files := h.files(grantBook{capabilityRead: nil})

	result, err := files.Read(h.ctx(), h.space, math.MaxUint64, 1)

	require.NoError(t, err)
	require.Equal(t, wittypes.ErrorInvalid{Value: "offset is out of range"}, result.Err)
}

func TestFsImportRemoveRefusesAnUnknownDepth(t *testing.T) {
	h := newHarness(t, http.DefaultClient, memoryVault{})
	files := h.files(grantBook{capabilityReadWrite: nil})

	result, err := files.Remove(h.ctx(), filepath.Join(h.space, "x"), witfs.Depth(7))

	require.NoError(t, err)
	require.True(t, result.Failed)
	require.IsType(t, wittypes.ErrorInvalid{}, result.Err)
}

const (
	capabilityRead      = "fs:read"
	capabilityReadWrite = "fs:read-write"
)

func statSpace(
	h *harness,
	files *filesystemhost.Fsimport,
) (
	failure wittypes.Error,
) {
	result, _ := files.Stat(h.ctx(), h.space)
	return result.Err
}

func mkdirInSpace(
	h *harness,
	files *filesystemhost.Fsimport,
) (
	failure wittypes.Error,
) {
	result, _ := files.Mkdir(h.ctx(), filepath.Join(h.space, "made"))
	return result.Err
}
