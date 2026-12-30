package filesystemhost_test

import (
	"context"
	"io"
	"log/slog"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/trace"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/filesystemhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/processgate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/processport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/keychain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witfs "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/fs"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
	"github.com/char2cs/crowbar/api/internal/internal/system"
)

func (h *harness) files(
	grants grantBook,
	allocated ...string,
) (
	files witfs.Host,
) {
	return filesystemhost.New(h.gate(grants), h.roots(allocated...), h.broker)
}

func TestFsImportReadsAndWritesInsideTheSpace(t *testing.T) {
	h := newHarness(t, http.DefaultClient)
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
		call       func(h *harness, files witfs.Host) wittypes.Error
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
			h := newHarness(t, http.DefaultClient)

			got := tt.call(h, h.files(tt.grants))

			require.Equal(t, tt.want, got)
			require.Len(t, h.leases.traces, tt.wantLeases)
		})
	}
}

func TestFsImportRefusesOutsideTheRoots(t *testing.T) {
	h := newHarness(t, http.DefaultClient)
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
	h := newHarness(t, http.DefaultClient)
	files := h.files(grantBook{capabilityReadWrite: nil}, allocated)

	result, err := files.Write(h.ctx(), filepath.Join(allocated, "a.txt"), []byte("x"))

	require.NoError(t, err)
	require.False(t, result.Failed)
}

func TestFsImportReadRefusesAnOffsetBeyondTheRange(t *testing.T) {
	h := newHarness(t, http.DefaultClient)
	files := h.files(grantBook{capabilityRead: nil})

	result, err := files.Read(h.ctx(), h.space, math.MaxUint64, 1)

	require.NoError(t, err)
	require.Equal(t, wittypes.ErrorInvalid{Value: "offset is out of range"}, result.Err)
}

func TestFsImportRemoveRefusesAnUnknownDepth(t *testing.T) {
	h := newHarness(t, http.DefaultClient)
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
	files witfs.Host,
) (
	failure wittypes.Error,
) {
	result, _ := files.Stat(h.ctx(), h.space)
	return result.Err
}

func mkdirInSpace(
	h *harness,
	files witfs.Host,
) (
	failure wittypes.Error,
) {
	result, _ := files.Mkdir(h.ctx(), filepath.Join(h.space, "made"))
	return result.Err
}

type harness struct {
	space  string
	home   string
	broker broker.Broker
	leases *failedCalls
	built  model.Context
}

func (h *harness) ctx() context.Context {
	return bound.Bind(context.Background(), h.built)
}

func (h *harness) gate(
	grants processport.ProcessGrants,
) (
	gate processgate.Requirer,
) {
	return processgate.NewGate(importOwner, grants, h.leases, func(extension.ID) {})
}

func (h *harness) roots(
	allocated ...string,
) (
	roots processgate.Scoper,
) {
	return processgate.NewRoots(importOwner, allocatedDirs{dirs: allocated})
}

type failedCalls struct {
	traces  []trace.ID
	reasons []string
	err     error
}

func (f *failedCalls) FailCall(
	_ context.Context,
	traceID trace.ID,
	cause error,
) error {
	f.traces = append(f.traces, traceID)
	f.reasons = append(f.reasons, cause.Error())
	return f.err
}

type grantBook map[string]error

func (b grantBook) Check(
	_ context.Context,
	_ extension.ID,
	capability registry.Capability,
) error {
	result, listed := b[string(capability)]
	if !listed {
		return verdict.Denied{Denial: verdict.Refuse(notListed)}
	}
	return result
}

func newHarness(
	t *testing.T,
	client *http.Client,
) (
	h *harness,
) {
	t.Helper()
	home, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	space := filepath.Join(home, "space")
	require.NoError(t, os.Mkdir(space, 0o755))
	limits := broker.DefaultLimits()
	limits.DrainWait = shortWait
	limits.Grace = shortWait
	host, err := broker.New(
		[]string{"PATH=" + os.Getenv("PATH")},
		limits,
		system.NewClock(),
		t.TempDir(),
		home,
		client,
		memoryVault{},
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)
	require.NoError(t, err)
	built := contextFor(event.UserOrigin())
	built.SpaceRoot = space
	built.TraceID = importTrace
	return &harness{
		space:  space,
		home:   home,
		broker: host,
		leases: &failedCalls{},
		built:  built,
	}
}

type memoryVault struct {
	items map[string]string
	err   error
}

func (m memoryVault) Get(
	key string,
) (
	value string,
	err error,
) {
	if m.err != nil {
		return "", m.err
	}
	value, ok := m.items[key]
	if !ok {
		return "", keychain.ErrSecretMissing
	}
	return value, nil
}

func (m memoryVault) Set(
	key string,
	value string,
) error {
	if m.err != nil {
		return m.err
	}
	m.items[key] = value
	return nil
}

func (m memoryVault) Delete(
	key string,
) error {
	delete(m.items, key)
	return nil
}

func needsApproval(
	capability string,
) error {
	return verdict.Denied{Denial: verdict.RequireApproval("git", capability)}
}

func needsApprovalWire(
	grant string,
) (
	wired wittypes.Error,
) {
	return wittypes.ErrorDenied{Value: wittypes.DenialNeedsApproval{Value: grant}}
}

func refused(
	reason string,
) wittypes.Error {
	return wittypes.ErrorDenied{Value: wittypes.DenialRefused{Value: reason}}
}

const (
	importOwner  extension.ID = "ext-a"
	importTrace  trace.ID     = "trace-1"
	shortWait                 = 50 * time.Millisecond
	notListed                 = "not in manifest"
	shellProgram              = "sh"
)

type allocatedDirs struct {
	dirs []string
	err  error
}

func (a allocatedDirs) Allocated(
	_ context.Context,
	_ extension.ID,
	_ string,
) (
	[]string,
	error,
) {
	return a.dirs, a.err
}

func contextFor(
	source event.Origin,
) model.Context {
	return model.Context{
		HostID:         "host",
		SpaceID:        "space-1",
		SpaceRoot:      "/work",
		FolderID:       "folder-1",
		FolderKey:      "repo:/a",
		ThreadID:       "thread-1",
		OwnedFolder:    "repo:/",
		Cwd:            "/work/a",
		TraceID:        "trace-1",
		IdempotencyKey: "key-1",
		Origin:         source,
		Deadline:       time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC).Add(ceiling.CallWallClock),
	}
}
