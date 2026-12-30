package record_test

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
)

const writesPerChange = 2

var errCrash = errors.New("killed")

type fakeBackend struct {
	rows    map[extension.ID]record.Entry
	facts   []event.Fact
	writes  int
	crashAt int
}

func newBackend() *fakeBackend {
	return &fakeBackend{rows: map[extension.ID]record.Entry{}}
}

func (b *fakeBackend) crashNow() error {
	b.writes++
	if b.writes == b.crashAt {
		return errCrash
	}
	return nil
}

func (b *fakeBackend) FindByKey(
	_ context.Context,
	id extension.ID,
) (
	*record.Entry,
	error,
) {
	row, ok := b.rows[id]
	if !ok {
		return nil, nil
	}
	return &row, nil
}

func (b *fakeBackend) Save(
	_ context.Context,
	item record.Entry,
) error {
	if err := b.crashNow(); err != nil {
		return err
	}
	b.rows[item.ID] = item
	return nil
}

func (b *fakeBackend) Delete(
	_ context.Context,
	id extension.ID,
) error {
	if err := b.crashNow(); err != nil {
		return err
	}
	delete(b.rows, id)
	return nil
}

func (b *fakeBackend) Native() any { return b }

func (b *fakeBackend) FindAll(
	_ context.Context,
) (
	[]record.Entry,
	error,
) {
	return slices.Collect(maps.Values(b.rows)), nil
}

func (b *fakeBackend) Emit(
	_ context.Context,
	_ any,
	fact event.Fact,
) error {
	if err := b.crashNow(); err != nil {
		return err
	}
	b.facts = append(b.facts, fact)
	return nil
}

func (b *fakeBackend) Atomically(
	ctx context.Context,
	fn func(tx store.Tx[record.Entry, extension.ID]) error,
) error {
	rows := map[extension.ID]record.Entry{}
	for id, row := range b.rows {
		rows[id] = row
	}
	facts := len(b.facts)
	if err := fn(b); err != nil {
		b.rows = rows
		b.facts = b.facts[:facts]
		return err
	}
	return nil
}

func sequentialIDs() func() string {
	var issued int
	return func() string {
		issued++
		return "install-" + strconv.Itoa(issued)
	}
}

func repositoryOn(
	backend *fakeBackend,
) record.Repository {
	return record.NewRepository(backend, backend, backend, sequentialIDs())
}

func TestRepository_InstallIDLifecycle(t *testing.T) {
	ctx := context.Background()
	backend := newBackend()
	repo := repositoryOn(backend)

	require.NoError(t, repo.Put(ctx, record.New(candidate("1.0.0", "a"))))
	installed, err := repo.Find(ctx, "quill")
	require.NoError(t, err)
	assert.Equal(t, "install-1", installed.InstallID)

	require.NoError(t, repo.Change(ctx, "quill", func(held *record.Entry) error {
		return held.Upgrade(candidate("1.1.0", "b"))
	}))
	updated, err := repo.Find(ctx, "quill")
	require.NoError(t, err)
	assert.Equal(t, "install-1", updated.InstallID)

	require.NoError(t, repo.Remove(ctx, "quill"))
	require.NoError(t, repo.Put(ctx, record.New(candidate("1.0.0", "a"))))
	reinstalled, err := repo.Find(ctx, "quill")
	require.NoError(t, err)
	assert.Equal(t, "install-2", reinstalled.InstallID)
}

func TestRepository_RecordsWithoutAnInstallIDGetOneOnTheirNextWrite(t *testing.T) {
	ctx := context.Background()
	backend := newBackend()
	backend.rows["quill"] = record.New(candidate("1.0.0", "a"))
	repo := repositoryOn(backend)

	require.NoError(t, repo.Change(ctx, "quill", (*record.Entry).Enable))

	held, err := repo.Find(ctx, "quill")
	require.NoError(t, err)
	assert.Equal(t, "install-1", held.InstallID)
}

func TestRepository_FailedQueueRecordHasNoInstallID(t *testing.T) {
	ctx := context.Background()
	repo := repositoryOn(newBackend())

	require.NoError(t, repo.Put(ctx, record.Failed("quill", "boom")))

	held, err := repo.Find(ctx, "quill")
	require.NoError(t, err)
	assert.Empty(t, held.InstallID)
}

func TestRepository_PutFindAndAnnounce(t *testing.T) {
	backend := newBackend()
	repo := repositoryOn(backend)

	require.NoError(t, repo.Put(t.Context(), record.New(candidate("1.0.0", "a"))))

	found, err := repo.Find(t.Context(), "quill")
	require.NoError(t, err)
	require.NotNil(t, found)
	assert.Equal(t, record.StateOff, found.State)
	require.Len(t, backend.facts, 1)
	assert.Equal(t, event.ExtensionChanged, backend.facts[0].Name)
	assert.Equal(t, "quill", backend.facts[0].Target)
	var payload map[string]string
	require.NoError(t, json.Unmarshal(backend.facts[0].Payload, &payload))
	assert.Equal(t, map[string]string{"id": "quill", "state": "off", "version": "1.0.0"}, payload)
}

func TestRepository_Decide(t *testing.T) {
	repo := repositoryOn(newBackend())

	first, err := repo.Decide(t.Context(), candidate("1.0.0", "a"))
	require.NoError(t, err)
	assert.Equal(t, record.OutcomeInstall, first)

	require.NoError(t, repo.Put(t.Context(), record.New(candidate("1.0.0", "a"))))

	again, err := repo.Decide(t.Context(), candidate("1.0.0", "a"))
	require.NoError(t, err)
	assert.Equal(t, record.OutcomeAlreadyInstalled, again)

	_, err = repo.Decide(t.Context(), candidate("1.0.0", "b"))
	require.ErrorIs(t, err, record.ErrDigestMismatch)
}

func TestRepository_ChangeOfAnUnknownIDIsNotFound(t *testing.T) {
	repo := repositoryOn(newBackend())

	err := repo.Change(t.Context(), "ghost", (*record.Entry).Enable)

	require.ErrorIs(t, err, fault.ErrNotFound)
}

func TestRepository_ChangeRefusedMutationWritesNothing(t *testing.T) {
	backend := newBackend()
	repo := repositoryOn(backend)
	require.NoError(t, repo.Put(t.Context(), record.New(candidate("1.0.0", "a"))))
	before := len(backend.facts)

	err := repo.Change(t.Context(), "quill", (*record.Entry).Accept)

	require.ErrorIs(t, err, fault.ErrInvalid)
	assert.Len(t, backend.facts, before)
}

type unchangedCase struct {
	name   string
	mutate func(*record.Entry) error
	writes bool
}

func TestRepository_ChangeThatLeavesTheEntryAsItWasWritesNothing(t *testing.T) {
	tests := []unchangedCase{
		{name: "nothing touched", mutate: func(*record.Entry) error { return nil }},
		{name: "a field set to what it was", mutate: func(held *record.Entry) error {
			same := *held.Staged
			held.Staged = &same
			return nil
		}},
		{name: "a changed field", mutate: func(held *record.Entry) error {
			held.Reason = "why"
			return nil
		}, writes: true},
		{name: "a changed value behind a pointer", mutate: func(held *record.Entry) error {
			held.Staged.Digest = "d3"
			return nil
		}, writes: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt unchangedCase) run(
	t *testing.T,
) {
	staged := record.Release{Version: "2.0.0", Digest: "d2"}
	backend := newBackend()
	repo := record.NewRepository(backend, backend, backend, func() string { return "install" })
	offered := staged
	require.NoError(t, repo.Put(t.Context(), record.Entry{ID: "git", Current: record.Release{Version: "1.0.0"}, Staged: &offered}))
	writes, facts := backend.writes, len(backend.facts)

	require.NoError(t, repo.Change(t.Context(), "git", tt.mutate))

	require.Equal(t, tt.writes, backend.writes > writes)
	require.Equal(t, tt.writes, len(backend.facts) > facts)
}

func TestRepository_RemoveDeletesAndAnnounces(t *testing.T) {
	backend := newBackend()
	repo := repositoryOn(backend)
	require.NoError(t, repo.Put(t.Context(), record.New(candidate("1.0.0", "a"))))

	require.NoError(t, repo.Remove(t.Context(), "quill"))

	found, err := repo.Find(t.Context(), "quill")
	require.NoError(t, err)
	assert.Nil(t, found)
	assert.Len(t, backend.facts, 2)
}

func TestRepository_RemoveRefusesWhatIsOn(t *testing.T) {
	backend := newBackend()
	repo := repositoryOn(backend)
	require.NoError(t, repo.Put(t.Context(), record.New(candidate("1.0.0", "a"))))
	require.NoError(t, repo.Change(t.Context(), "quill", (*record.Entry).Enable))

	err := repo.Remove(t.Context(), "quill")

	require.ErrorIs(t, err, record.ErrStillOn)
	found, findErr := repo.Find(t.Context(), "quill")
	require.NoError(t, findErr)
	assert.NotNil(t, found)
}

func TestRepository_Migrate(t *testing.T) {
	repo := repositoryOn(newBackend())
	require.NoError(t, repo.Put(t.Context(), record.New(candidate("1.0.0", "a"))))
	boom := errors.New("disk")

	require.ErrorIs(t, repo.Migrate(t.Context(), "quill", 2, func(any) error { return boom }), boom)
	require.NoError(t, repo.Migrate(t.Context(), "quill", 3, func(any) error { return nil }))
	require.ErrorIs(t, repo.Migrate(t.Context(), "ghost", 3, func(any) error { return nil }), fault.ErrNotFound)

	found, err := repo.Find(t.Context(), "quill")
	require.NoError(t, err)
	assert.Equal(t, 3, found.StorageVersion)
}

func TestRepository_EveryWriteIsAllOrNothing(t *testing.T) {
	steps := []struct {
		name   string
		mutate func(*record.Entry) error
	}{
		{"enable", (*record.Entry).Enable},
		{"upgrade swaps the pointer in one write", upgradeTo110},
		{"stage", stageAs110},
		{"begin uninstall", (*record.Entry).BeginUninstall},
	}
	for _, step := range steps {
		crashAtEveryWrite(t, step.name, step.mutate)
	}
}

func crashAtEveryWrite(
	t *testing.T,
	name string,
	mutate func(*record.Entry) error,
) {
	t.Helper()
	for crashAt := 1; crashAt <= writesPerChange; crashAt++ {
		t.Run(name+" crashing at write "+strconv.Itoa(crashAt), func(t *testing.T) {
			assertAllOrNothing(t, mutate, crashAt)
		})
	}
}

func upgradeTo110(
	rec *record.Entry,
) error {
	return rec.Upgrade(candidate("1.1.0", "b"))
}

func stageAs110(
	rec *record.Entry,
) error {
	return rec.Stage(candidate("1.1.0", "b"))
}

func assertAllOrNothing(
	t *testing.T,
	mutate func(*record.Entry) error,
	crashAt int,
) {
	t.Helper()
	backend := newBackend()
	repo := repositoryOn(backend)
	require.NoError(t, repo.Put(t.Context(), record.New(candidate("1.0.0", "a"))))
	original := backend.rows["quill"]
	expected := original
	require.NoError(t, mutate(&expected))
	facts := len(backend.facts)
	backend.writes = 0
	backend.crashAt = crashAt

	err := repo.Change(t.Context(), "quill", mutate)

	require.ErrorIs(t, err, errCrash)
	assert.Equal(t, original, backend.rows["quill"])
	assert.Len(t, backend.facts, facts)

	backend.crashAt = 0
	require.NoError(t, repo.Change(t.Context(), "quill", mutate))
	assert.Equal(t, expected, backend.rows["quill"])
	assert.Len(t, backend.facts, facts+1)
}

func TestRepository_FindFailureIsWrapped(t *testing.T) {
	repo := record.NewRepository(failingReads{}, newBackend(), newBackend(), sequentialIDs())

	_, err := repo.Find(t.Context(), "quill")

	require.ErrorIs(t, err, errCrash)
}

type failingReads struct{}

func (failingReads) FindByKey(
	_ context.Context,
	_ extension.ID,
) (
	*record.Entry,
	error,
) {
	return nil, errCrash
}

func (failingReads) Save(
	_ context.Context,
	_ record.Entry,
) error {
	return errCrash
}

func (failingReads) Delete(
	_ context.Context,
	_ extension.ID,
) error {
	return errCrash
}

func released(
	id extension.ID,
	installID string,
) record.Entry {
	held := record.New(candidate("1.0.0", "a"))
	held.ID = id
	held.InstallID = installID
	return held
}

func TestRepository_IdentifyAll(t *testing.T) {
	ctx := t.Context()
	backend := newBackend()
	backend.rows["legacy"] = released("legacy", "")
	backend.rows["kept"] = released("kept", "old")
	backend.rows["failed"] = record.Failed("failed", "boom")
	repo := repositoryOn(backend)

	require.NoError(t, repo.IdentifyAll(ctx))

	tests := []struct {
		id       extension.ID
		want     string
		sequence int
	}{
		{"legacy", "install-1", 2},
		{"kept", "old", 1},
		{"failed", "", 0},
	}
	for _, tc := range tests {
		t.Run(string(tc.id), func(t *testing.T) {
			held, err := repo.Find(ctx, tc.id)
			require.NoError(t, err)
			assert.Equal(t, tc.want, held.InstallID)
			assert.Equal(t, tc.sequence, held.Sequence)
		})
	}
	assert.Len(t, backend.facts, 2)
}

var errListed = errors.New("disk")

type unreadableTx struct {
	*fakeBackend
}

func (unreadableTx) FindAll(
	context.Context,
) (
	[]record.Entry,
	error,
) {
	return nil, errListed
}

type unreadableStore struct {
	*fakeBackend
}

func (s unreadableStore) Atomically(
	_ context.Context,
	fn func(tx store.Tx[record.Entry, extension.ID]) error,
) error {
	return fn(unreadableTx(s))
}

func TestRepositoryList(t *testing.T) {
	ctx := context.Background()
	backend := newBackend()
	repo := repositoryOn(backend)
	for _, id := range []extension.ID{"alpha", "beta"} {
		require.NoError(t, repo.Put(ctx, record.New(record.Candidate{ID: id})))
	}

	listed, err := repo.List(ctx)

	require.NoError(t, err)
	var ids []extension.ID
	for _, held := range listed {
		ids = append(ids, held.ID)
	}
	assert.ElementsMatch(t, []extension.ID{"alpha", "beta"}, ids)
}

func TestRepositoryListWrapsAFailedRead(t *testing.T) {
	backend := newBackend()

	_, err := record.NewRepository(backend, unreadableStore{fakeBackend: backend}, backend, sequentialIDs()).List(context.Background())

	require.ErrorIs(t, err, errListed)
}

type failCase struct {
	name      string
	installed bool
	want      record.State
	reason    string
}

func TestRepository_FailRecordsAQueueFailureOnlyWhereNothingIsInstalled(t *testing.T) {
	tests := []failCase{
		{name: "an id never installed", want: record.StateQueueFailed, reason: "bad digest"},
		{name: "an id already installed", installed: true, want: record.StateOff},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c failCase) check(t *testing.T) {
	repo := repositoryOn(newBackend())
	if c.installed {
		require.NoError(t, repo.Put(t.Context(), record.New(candidate("1.0.0", "a"))))
	}

	require.NoError(t, repo.Fail(t.Context(), "quill", "bad digest"))

	found, err := repo.Find(t.Context(), extension.ID("quill"))
	require.NoError(t, err)
	require.NotNil(t, found)
	assert.Equal(t, c.want, found.State)
	assert.Equal(t, c.reason, found.Reason)
}

func TestRepository_FailReportsAWriteFailure(t *testing.T) {
	backend := newBackend()
	backend.crashAt = 1

	err := repositoryOn(backend).Fail(t.Context(), "quill", "boom")

	require.ErrorIs(t, err, errCrash)
}

func candidate(
	version record.Version,
	digest string,
) record.Candidate {
	return record.Candidate{
		ID:      "quill",
		Release: record.Release{Version: version, Digest: digest},
		Compat:  record.CompatSupported,
	}
}

func installedAt(
	version record.Version,
) *record.Entry {
	installed := record.New(candidate(version, "a"))
	return &installed
}

func assertDecision(
	t *testing.T,
	got record.Outcome,
	err error,
	want record.Outcome,
	wantErr error,
	wantExit int,
) {
	t.Helper()
	if wantErr == nil {
		require.NoError(t, err)
		assert.Equal(t, want, got)
		return
	}
	require.ErrorIs(t, err, wantErr)
	var exiter interface{ Exit() int }
	require.ErrorAs(t, err, &exiter)
	assert.Equal(t, wantExit, exiter.Exit())
}

func TestDecide(t *testing.T) {
	newer := candidate("1.0.0", "a")
	newer.Compat = record.CompatNeedsNewer
	carried := installedAt("1.0.0")
	carried.Bundled = true
	failed := record.Failed("quill", "boom")

	tests := []struct {
		name      string
		installed *record.Entry
		offered   record.Candidate
		want      record.Outcome
		wantErr   error
		wantExit  int
	}{
		{"fresh install", nil, candidate("1.0.0", "a"), record.OutcomeInstall, nil, 0},
		{"after a failed queue", &failed, candidate("1.0.0", "a"), record.OutcomeInstall, nil, 0},
		{"same everything", installedAt("1.0.0"), candidate("1.0.0", "a"), record.OutcomeAlreadyInstalled, nil, 0},
		{"same version other digest", installedAt("1.0.0"), candidate("1.0.0", "b"), "", record.ErrDigestMismatch, record.ExitDigestMismatch},
		{"lower version", installedAt("1.1.0"), candidate("1.0.0", "b"), "", record.ErrDowngrade, record.ExitDowngrade},
		{"higher version", installedAt("1.0.0"), candidate("1.0.1", "b"), record.OutcomeUpdate, nil, 0},
		{"the id of one that came with Crowbar", carried, candidate("1.0.1", "b"), "", record.ErrReserved, record.ExitReserved},
		{"newer world", installedAt("1.0.0"), newer, "", record.ErrNeedsNewer, record.ExitNeedsNewer},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := record.Decide(tt.installed, tt.offered)

			assertDecision(t, got, err, tt.want, tt.wantErr, tt.wantExit)
		})
	}
}
