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

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/trace"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/processgate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/processport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/keychain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/internal/system"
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
		return verdict.Denied{Denial: verdict.Refuse(notListed)}
	}
	return result
}

func needsApproval(
	capability string,
) error {
	return verdict.Denied{Denial: verdict.RequireApproval("git", capability)}
}

type failedCalls struct {
	traces  []trace.ID
	reasons []string
	causes  []error
	err     error
}

func (f *failedCalls) FailCall(
	_ context.Context,
	traceID trace.ID,
	cause error,
) error {
	f.traces = append(f.traces, traceID)
	f.reasons = append(f.reasons, cause.Error())
	f.causes = append(f.causes, cause)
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
			h := newHarness(t, http.DefaultClient)

			call, err := h.gate(tt.grants).Require(h.ctx(), tt.capabilities...)

			requireGateOutcome(t, err, tt.wantErr)
			require.Equal(t, h.space, call.SpaceRoot)
			require.Equal(t, repeatTrace(tt.wantLeases), h.leases.traces)
			requireUnapproved(t, h.leases.causes)
		})
	}
}

func requireUnapproved(
	t *testing.T,
	causes []error,
) {
	t.Helper()
	for _, cause := range causes {
		var unapproved verdict.Unapproved
		require.ErrorAs(t, cause, &unapproved)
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
	h := newHarness(t, http.DefaultClient)
	h.leases.err = errors.New("lease store down")

	_, err := h.gate(grantBook{"secret": needsApproval("secret")}).Require(h.ctx(), "secret")

	require.ErrorIs(t, err, verdict.ErrNeedsApproval)
	require.ErrorContains(t, err, "lease store down")
}

func TestGateRequireRefusesAnUnboundContext(t *testing.T) {
	h := newHarness(t, http.DefaultClient)

	_, err := h.gate(grantBook{"secret": nil}).Require(context.Background(), "secret")

	require.ErrorIs(t, err, fault.ErrFailed)
	require.Empty(t, h.leases.traces)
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

type countCase struct {
	name   string
	grants grantBook
	want   int
}

func TestGateCountsARefusedCallOnce(t *testing.T) {
	tests := []countCase{
		{name: "not listed", grants: grantBook{}, want: 1},
		{name: "not approved", grants: grantBook{"fs:read": needsApproval("fs:read")}, want: 1},
		{name: "the second capability is approved", grants: grantBook{"fs:read-write": nil}},
		{name: "a check that fails is no denial", grants: grantBook{"fs:read": errors.New("disk")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

type denialCount struct {
	counted int
}

func (c *denialCount) add(
	extension.ID,
) {
	c.counted++
}

func (tt countCase) check(t *testing.T) {
	h := newHarness(t, http.DefaultClient)
	denials := &denialCount{}
	gate := processgate.NewGate(importOwner, tt.grants, h.leases, denials.add)

	_, err := gate.Require(h.ctx(), registry.Capability("fs:read"), registry.Capability("fs:read-write"))

	require.Equal(t, tt.want > 0, errors.Is(err, verdict.ErrDenied))
	require.Equal(t, tt.want, denials.counted)
}
