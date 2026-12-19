package processhost_test

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/boundary"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/gate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/filesystemhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/keyed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/rejection"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
	"github.com/stretchr/testify/require"
)

func (h *harness) Files(
	grants gate.Grants,
	allocated ...string,
) (
	files filesystemhost.Filesystem,
) {
	return filesystemhost.New(h.Gate(grants), h.Roots(allocated...), h.Broker)
}

func NewAllocatedDirs(
	dirs []string,
	err error,
) allocatedDirs {
	return allocatedDirs{Dirs: dirs, Err: err}
}

type allocatedDirs struct {
	Dirs []string
	Err  error
}

func (a allocatedDirs) Allocated(
	_ context.Context,
	_ domain.ExtensionID,
	_ string,
) (
	[]string,
	error,
) {
	return a.Dirs, a.Err
}

func NewFailedCalls() *failedCalls {
	return &failedCalls{}
}

type failedCalls struct {
	Traces  []domain.TraceID
	Reasons []string
	Err     error
}

func (f *failedCalls) FailCall(
	_ context.Context,
	trace domain.TraceID,
	reason string,
) error {
	f.Traces = append(f.Traces, trace)
	f.Reasons = append(f.Reasons, reason)
	return f.Err
}

type grantBook map[string]error

func (b grantBook) Check(
	_ context.Context,
	_ domain.ExtensionID,
	capability registry.Capability,
) error {
	result, listed := b[string(capability)]
	if !listed {
		return verdict.Denied{Denial: verdict.Refused{Reason: NotListed}}
	}
	return result
}

type harness struct {
	Space  string
	Home   string
	Broker *broker.Broker
	Leases *failedCalls
	Built  model.Context
}

func (h *harness) Ctx() (bounded context.Context) {
	return bound.Bind(context.Background(), h.Built)
}

func (h *harness) Gate(
	grants gate.Grants,
) (
	built gate.Gate,
) {
	return gate.New(ImportOwner, grants, h.Leases)
}

func (h *harness) Roots(
	allocated ...string,
) (
	roots boundary.Roots,
) {
	return boundary.New(ImportOwner, NewAllocatedDirs(allocated, nil))
}

const ImportOwner domain.ExtensionID = "ext-a"

const ImportTrace domain.TraceID = "trace-1"

type memoryVault struct {
	Items map[string]string
	Err   error
}

func (m memoryVault) Get(
	key string,
) (
	value string,
	err error,
) {
	if m.Err != nil {
		return "", m.Err
	}
	value, ok := m.Items[key]
	if !ok {
		return "", rejection.ErrSecretMissing
	}
	return value, nil
}

func (m memoryVault) Set(
	key string,
	value string,
) error {
	if m.Err != nil {
		return m.Err
	}
	m.Items[key] = value
	return nil
}

func (m memoryVault) Delete(
	key string,
) error {
	delete(m.Items, key)
	return nil
}

func NeedsApproval(
	capability string,
) error {
	return verdict.Denied{Denial: verdict.NeedsApproval{Grant: capability}}
}

func NewHarness(
	t *testing.T,
	client *http.Client,
	vault memoryVault,
) (
	h *harness,
) {
	t.Helper()
	home, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	space := filepath.Join(home, "space")
	require.NoError(t, os.Mkdir(space, 0o755))
	limits := broker.DefaultLimits()
	limits.DrainWait = ShortWait
	limits.Grace = ShortWait
	host, err := broker.New(
		[]string{"PATH=" + os.Getenv("PATH")},
		limits,
		broker.SystemClock(),
		t.TempDir(),
		home,
		client,
		vault,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)
	require.NoError(t, err)
	call := SampleCall()
	call.SpaceRoot = space
	call.TraceID = ImportTrace
	built := NewContract().Action(call, domain.UserOrigin())
	return &harness{
		Space:  space,
		Home:   home,
		Broker: host,
		Leases: NewFailedCalls(),
		Built:  built,
	}
}

const NotListed = "not in manifest"

const ShellProgram = "sh"

const ShortWait = 50 * time.Millisecond

type templateBook map[string]broker.Command

func (b templateBook) Template(
	_ domain.ExtensionID,
	name string,
) (
	command broker.Command,
	declared bool,
) {
	command, declared = b[name]
	return command, declared
}

const Allocated = "/home/u/.crowbar/spaces/space-1/git/feat.1"

const SpaceID = "space-1"

const SpaceRoot = "/work"

func Refused(
	reason string,
) runtime.Error {
	return runtime.ErrorDenied{Value: runtime.DenialRefused{Value: reason}}
}

func NeedsApprovalWire(
	grant string,
) (
	wired runtime.Error,
) {
	return runtime.ErrorDenied{Value: runtime.DenialNeedsApproval{Value: grant}}
}

func Epoch() time.Time {
	return time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
}

func NewFixedClock(
	at time.Time,
) fixedClock {
	return fixedClock{at: at}
}

type fixedClock struct{ at time.Time }

func (c fixedClock) Now() time.Time { return c.at }

func NewContract() contract.Contract {
	return contract.New(NewFixedClock(Epoch()), NewMemoryLedger())
}

func SampleCall() scope.Call {
	return scope.Call{
		Scope: scope.Scope{
			HostID:      "host",
			SpaceID:     "space-1",
			SpaceRoot:   "/work",
			FolderID:    "folder-1",
			FolderKey:   "repo:/a",
			ThreadID:    "thread-1",
			OwnedFolder: "repo:/",
			Cwd:         "/work/a",
			TraceID:     "trace-1",
		},
		IdempotencyKey: "key-1",
	}
}

type memoryLedger struct {
	Entries map[keyed.Key]remembered
}

func (l *memoryLedger) Replay(
	_ context.Context,
	key keyed.Key,
	args []byte,
) (
	result []byte,
	found bool,
	err error,
) {
	entry, ok := l.Entries[key]
	if !ok {
		return nil, false, nil
	}
	if !bytes.Equal(entry.Args, args) {
		return nil, false, fault.Invalid{Reason: "replay diverged"}
	}
	return entry.Result, true, nil
}

func (l *memoryLedger) Remember(
	_ context.Context,
	key keyed.Key,
	args []byte,
	result []byte,
) error {
	l.Entries[key] = remembered{Args: args, Result: result}
	return nil
}

func NewMemoryLedger() *memoryLedger {
	return &memoryLedger{Entries: map[keyed.Key]remembered{}}
}

type remembered struct {
	Args   []byte
	Result []byte
}
