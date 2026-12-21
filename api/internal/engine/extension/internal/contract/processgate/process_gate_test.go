package processgate_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/domain/trace"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/processgate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/launch"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/keychain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const (
	importOwner  extension.ID = "ext-a"
	importTrace  trace.ID     = "trace-1"
	shortWait                 = 50 * time.Millisecond
	notListed                 = "not in manifest"
	shellProgram              = "sh"
)

type grantBook map[string]error

func (b grantBook) Check(
	_ context.Context,
	_ extension.ID,
	capability registry.Capability,
) error {
	result, listed := b[string(capability)]
	if !listed {
		return verdict.Denied{Denial: verdict.Refused{Reason: notListed}}
	}
	return result
}

type failingGrants struct {
	err error
}

func (f failingGrants) Check(
	_ context.Context,
	_ extension.ID,
	_ registry.Capability,
) error {
	return f.err
}

func needsApproval(
	capability string,
) error {
	return verdict.Denied{Denial: verdict.NeedsApproval{Grant: capability}}
}

type failedCalls struct {
	traces  []trace.ID
	reasons []string
	err     error
}

func (f *failedCalls) FailCall(
	_ context.Context,
	trace trace.ID,
	reason string,
) error {
	f.traces = append(f.traces, trace)
	f.reasons = append(f.reasons, reason)
	return f.err
}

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

type templateBook map[string]launch.Command

func (b templateBook) Template(
	_ extension.ID,
	name string,
) (
	command launch.Command,
	declared bool,
) {
	command, declared = b[name]
	return command, declared
}

type hostList []string

func (h hostList) Hosts(
	_ context.Context,
	_ extension.ID,
) (
	[]string,
	error,
) {
	return h, nil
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

type harness struct {
	space  string
	home   string
	broker broker.Broker
	leases *failedCalls
	built  model.Context
}

func newHarness(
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
	limits.DrainWait = shortWait
	limits.Grace = shortWait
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
	built := contextFor(origin.User())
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

func (h *harness) ctx() context.Context {
	return bound.Bind(context.Background(), h.built)
}

func (h *harness) gate(
	grants processgate.ProcessGrants,
) (
	gate *processgate.ProcessGate,
) {
	return processgate.NewProcessGate(importOwner, grants, h.leases)
}

func (h *harness) roots(
	allocated ...string,
) (
	roots *processgate.ProcessRoots,
) {
	return processgate.NewProcessRoots(importOwner, allocatedDirs{dirs: allocated})
}

func TestGateRequire(t *testing.T) {
	tests := []struct {
		name         string
		grants       grantBook
		capabilities []registry.Capability
		wantErr      string
		wantLeases   int
	}{
		{name: "approved", grants: grantBook{"fs:read": nil}, capabilities: []registry.Capability{"fs:read"}},
		{name: "any one approved is enough", grants: grantBook{"fs:read-write": needsApproval("fs:read-write"), "fs:read": nil}, capabilities: []registry.Capability{"fs:read", "fs:read-write"}},
		{name: "not listed is refused and leaves leases alone", grants: grantBook{}, capabilities: []registry.Capability{"fs:read"}, wantErr: "refused"},
		{name: "missing grant fails the call's leases", grants: grantBook{"fs:read": needsApproval("fs:read")}, capabilities: []registry.Capability{"fs:read"}, wantErr: "needs approval", wantLeases: 1},
		{name: "needs approval outranks refused", grants: grantBook{"fs:read-write": needsApproval("fs:read-write")}, capabilities: []registry.Capability{"fs:read", "fs:read-write"}, wantErr: "needs approval", wantLeases: 1},
		{name: "needs approval is kept when a later grant is refused", grants: grantBook{"fs:read": needsApproval("fs:read")}, capabilities: []registry.Capability{"fs:read", "fs:read-write"}, wantErr: "needs approval", wantLeases: 1},
		{name: "store failure is not a denial", grants: grantBook{"fs:read": errors.New("store down")}, capabilities: []registry.Capability{"fs:read"}, wantErr: "store down"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newHarness(t, http.DefaultClient, memoryVault{})

			call, err := h.gate(tt.grants).Require(h.ctx(), tt.capabilities...)

			requireGateOutcome(t, err, tt.wantErr)
			require.Equal(t, h.space, call.SpaceRoot)
			require.Equal(t, repeatTrace(tt.wantLeases), h.leases.traces)
		})
	}
}

func requireGateOutcome(
	t *testing.T,
	err error,
	want string,
) {
	t.Helper()
	if want == "" {
		require.NoError(t, err)
		return
	}
	require.ErrorContains(t, err, want)
}

func repeatTrace(
	count int,
) (
	traces []trace.ID,
) {
	for range count {
		traces = append(traces, importTrace)
	}
	return traces
}

func TestGateRequireKeepsTheDenialWhenLeasesFail(t *testing.T) {
	h := newHarness(t, http.DefaultClient, memoryVault{})
	h.leases.err = errors.New("lease store down")

	_, err := h.gate(grantBook{"secret": needsApproval("secret")}).Require(h.ctx(), "secret")

	require.ErrorIs(t, err, verdict.ErrNeedsApproval)
	require.ErrorContains(t, err, "lease store down")
}

func TestGateRequireRefusesAnUnboundContext(t *testing.T) {
	h := newHarness(t, http.DefaultClient, memoryVault{})

	_, err := h.gate(grantBook{"secret": nil}).Require(context.Background(), "secret")

	require.ErrorIs(t, err, fault.ErrFailed)
	require.Empty(t, h.leases.traces)
}

func sampleCall() scope.ContextCall {
	return scope.ContextCall{
		ContextScope: scope.ContextScope{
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

func contextFor(
	source origin.Origin,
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
