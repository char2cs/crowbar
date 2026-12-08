package registry_test

import (
	"context"
	"errors"
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
)

const gitID = domain.ExtensionID("git")

var errRead = errors.New("read failed")

func stamp() time.Time {
	return time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)
}

type shelf struct {
	items map[domain.ExtensionID]grant.Book
}

func (s *shelf) FindByKey(
	_ context.Context,
	id domain.ExtensionID,
) (
	*grant.Book,
	error,
) {
	item, ok := s.items[id]
	if !ok {
		return nil, nil
	}
	item.Grants = slices.Clone(item.Grants)
	return &item, nil
}

func (s *shelf) Save(
	_ context.Context,
	item grant.Book,
) error {
	s.items[item.Extension] = item
	return nil
}

func (s *shelf) Delete(
	_ context.Context,
	id domain.ExtensionID,
) error {
	delete(s.items, id)
	return nil
}

func (s *shelf) Atomically(
	_ context.Context,
	fn func(tx port.StoreTx[grant.Book, domain.ExtensionID]) error,
) error {
	snapshot := maps.Clone(s.items)
	if err := fn(shelfTx{shelf: s}); err != nil {
		s.items = snapshot
		return err
	}
	return nil
}

type shelfTx struct {
	*shelf
}

func (shelfTx) Native() any { return nil }

type enrolment struct {
	records  *backend
	books    *shelf
	registry *registry.Registry
	asks     map[string]grant.Ask
	storage  int
	readErr  error
}

func newEnrolment() (e *enrolment) {
	e = &enrolment{records: newBackend(), books: &shelf{items: map[domain.ExtensionID]grant.Book{}}}
	e.asks = map[string]grant.Ask{
		"1.0.0": {Capabilities: []grant.Capability{grant.Process("git"), grant.FSReadWrite}},
		"1.1.0": {Capabilities: []grant.Capability{grant.Process("git"), grant.FSReadWrite, grant.MCP}},
	}
	e.boot()
	return e
}

func (e *enrolment) boot() {
	e.registry = registry.New(e.records, e.records)
}

func (e *enrolment) approvals() *grant.Approvals {
	return grant.New(e.books, e.books)
}

func (e *enrolment) enroll(
	version string,
) error {
	read := func(
		_ context.Context,
		unpacked bundle.Unpacked,
	) (
		registry.Offer,
		grant.Ask,
		int,
		error,
	) {
		return registry.Offer{ID: unpacked.ID}, e.asks[unpacked.Version], e.storage, e.readErr
	}
	enroller := registry.NewEnroll(e.registry, e.approvals(), read, stamp)
	return enroller.Enroll(context.Background(), bundle.Unpacked{ID: gitID, Version: version, Digest: "d-" + version})
}

func (e *enrolment) states() (states map[grant.Capability]grant.State) {
	listed, _ := e.approvals().List(context.Background(), gitID)
	states = map[grant.Capability]grant.State{}
	for _, item := range listed {
		states[item.Capability] = item.State
	}
	return states
}

func TestEnroll_FirstRun(t *testing.T) {
	e := newEnrolment()

	require.NoError(t, e.enroll("1.0.0"))

	got, err := e.registry.Find(context.Background(), gitID)
	require.NoError(t, err)
	require.Equal(t, registry.Release{Version: "1.0.0", Digest: "d-1.0.0"}, got.Current)
	require.Equal(t, record.DesiredEnabled, got.Desired)
	require.Equal(t, record.StateIdle, got.State)
	listed, err := e.approvals().List(context.Background(), gitID)
	require.NoError(t, err)
	require.Len(t, listed, 2)
	for _, item := range listed {
		require.Equal(t, grant.Approved, item.State)
		require.Equal(t, grant.BasisInstall, item.Basis)
		require.Equal(t, grant.Decision{Client: "engine", At: stamp()}, item.Decision)
	}
}

func TestEnroll_ReadFailure(t *testing.T) {
	e := newEnrolment()
	e.readErr = errRead

	require.ErrorIs(t, e.enroll("1.0.0"), errRead)

	got, err := e.registry.Find(context.Background(), gitID)
	require.NoError(t, err)
	require.Nil(t, got)
}

func TestEnroll_LaterRun(t *testing.T) {
	tests := []struct {
		name        string
		prepare     func(t *testing.T, e *enrolment)
		wantDesired record.Desired
		wantStates  map[grant.Capability]grant.State
	}{
		{
			name:        "on stays on and the update approves what it adds",
			wantDesired: record.DesiredEnabled,
			wantStates: map[grant.Capability]grant.State{
				grant.Process("git"): grant.Approved, grant.FSReadWrite: grant.Approved, grant.MCP: grant.Approved,
			},
		},
		{
			name:        "off stays off and the update still approves what it adds",
			prepare:     turnOff,
			wantDesired: record.DesiredDisabled,
			wantStates: map[grant.Capability]grant.State{
				grant.Process("git"): grant.Approved, grant.FSReadWrite: grant.Approved, grant.MCP: grant.Approved,
			},
		},
		{
			name:        "a revoked grant stays revoked",
			prepare:     revokeWrite,
			wantDesired: record.DesiredEnabled,
			wantStates: map[grant.Capability]grant.State{
				grant.Process("git"): grant.Approved, grant.FSReadWrite: grant.Revoked, grant.MCP: grant.Approved,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runLater(t, tt.prepare, tt.wantDesired, tt.wantStates)
		})
	}
}

func turnOff(
	t *testing.T,
	e *enrolment,
) {
	t.Helper()
	require.NoError(t, e.registry.Disable(context.Background(), gitID))
}

func revokeWrite(
	t *testing.T,
	e *enrolment,
) {
	t.Helper()
	require.NoError(t, e.approvals().Revoke(context.Background(), "git:"+string(grant.FSReadWrite), grant.Decision{}))
}

func runLater(
	t *testing.T,
	prepare func(t *testing.T, e *enrolment),
	wantDesired record.Desired,
	wantStates map[grant.Capability]grant.State,
) {
	t.Helper()
	e := newEnrolment()
	require.NoError(t, e.enroll("1.0.0"))
	if prepare != nil {
		prepare(t, e)
	}
	e.boot()

	require.NoError(t, e.enroll("1.1.0"))

	got, err := e.registry.Find(context.Background(), gitID)
	require.NoError(t, err)
	require.Equal(t, registry.Release{Version: "1.1.0", Digest: "d-1.1.0"}, got.Current)
	require.Equal(t, &registry.Release{Version: "1.0.0", Digest: "d-1.0.0"}, got.Previous)
	require.Equal(t, wantDesired, got.Desired)
	require.Equal(t, wantStates, e.states())
}

func TestEnroll_SameVersionChangesNothing(t *testing.T) {
	e := newEnrolment()
	require.NoError(t, e.enroll("1.0.0"))
	e.boot()

	require.NoError(t, e.enroll("1.0.0"))

	got, err := e.registry.Find(context.Background(), gitID)
	require.NoError(t, err)
	require.Nil(t, got.Previous)
	require.Equal(t, record.StateIdle, got.State)
	require.Len(t, e.states(), 2)
}

func TestEnroll_OlderEngineRunsItsOwnGit(t *testing.T) {
	e := newEnrolment()
	require.NoError(t, e.enroll("1.1.0"))
	e.boot()

	require.NoError(t, e.enroll("1.0.0"))

	got, err := e.registry.Find(context.Background(), gitID)
	require.NoError(t, err)
	require.Equal(t, registry.Release{Version: "1.0.0", Digest: "d-1.0.0"}, got.Current)
}

func TestEnroll_StorageVersion(t *testing.T) {
	tests := []struct {
		name       string
		stored     int
		bundled    int
		wantState  record.State
		wantReason string
	}{
		{name: "stored equal to bundled runs", stored: 1, bundled: 1, wantState: record.StateIdle},
		{name: "stored newer than bundled needs a newer Crowbar", stored: 2, bundled: 1, wantState: record.StateNeedsNewerCrowbar, wantReason: "needs a newer Crowbar"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runStorage(t, tt.stored, tt.bundled, tt.wantState, tt.wantReason)
		})
	}
}

func runStorage(
	t *testing.T,
	stored int,
	bundled int,
	wantState record.State,
	wantReason string,
) {
	t.Helper()
	e := newEnrolment()
	require.NoError(t, e.enroll("1.0.0"))
	held := e.records.rows[gitID]
	held.StorageVersion = stored
	e.records.rows[gitID] = held
	e.boot()
	e.storage = bundled

	require.NoError(t, e.enroll("1.1.0"))

	got, err := e.registry.Find(context.Background(), gitID)
	require.NoError(t, err)
	require.Equal(t, wantState, got.State)
	require.Equal(t, wantReason, got.Reason)
}
