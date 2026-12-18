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

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
)

const writesPerChange = 2

var errCrash = errors.New("killed")

type fakeBackend struct {
	rows    map[domain.ExtensionID]record.Record
	facts   []event.Fact
	writes  int
	crashAt int
}

func newBackend() *fakeBackend {
	return &fakeBackend{rows: map[domain.ExtensionID]record.Record{}}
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
	id domain.ExtensionID,
) (
	*record.Record,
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
	item record.Record,
) error {
	if err := b.crashNow(); err != nil {
		return err
	}
	b.rows[item.ID] = item
	return nil
}

func (b *fakeBackend) Delete(
	_ context.Context,
	id domain.ExtensionID,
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
	[]record.Record,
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
	fn func(tx store.StoreTx[record.Record, domain.ExtensionID]) error,
) error {
	rows := map[domain.ExtensionID]record.Record{}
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
) *record.Repository {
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

	require.NoError(t, repo.Change(ctx, "quill", func(held *record.Record) error {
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

	require.NoError(t, repo.Change(ctx, "quill", (*record.Record).Enable))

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

	err := repo.Change(t.Context(), "ghost", (*record.Record).Enable)

	require.ErrorIs(t, err, model.ErrNotFound)
}

func TestRepository_ChangeRefusedMutationWritesNothing(t *testing.T) {
	backend := newBackend()
	repo := repositoryOn(backend)
	require.NoError(t, repo.Put(t.Context(), record.New(candidate("1.0.0", "a"))))
	before := len(backend.facts)

	err := repo.Change(t.Context(), "quill", (*record.Record).Accept)

	require.ErrorIs(t, err, model.ErrInvalid)
	assert.Len(t, backend.facts, before)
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
	require.NoError(t, repo.Change(t.Context(), "quill", (*record.Record).Enable))

	err := repo.Remove(t.Context(), "quill")

	require.ErrorIs(t, err, record.ErrStillOn)
	found, findErr := repo.Find(t.Context(), "quill")
	require.NoError(t, findErr)
	assert.NotNil(t, found)
}

func TestRepository_EveryWriteIsAllOrNothing(t *testing.T) {
	steps := []struct {
		name   string
		mutate func(*record.Record) error
	}{
		{"enable", (*record.Record).Enable},
		{"upgrade swaps the pointer in one write", upgradeTo110},
		{"stage", stageAs110},
		{"begin uninstall", (*record.Record).BeginUninstall},
	}
	for _, step := range steps {
		crashAtEveryWrite(t, step.name, step.mutate)
	}
}

func crashAtEveryWrite(
	t *testing.T,
	name string,
	mutate func(*record.Record) error,
) {
	t.Helper()
	for crashAt := 1; crashAt <= writesPerChange; crashAt++ {
		t.Run(name+" crashing at write "+strconv.Itoa(crashAt), func(t *testing.T) {
			assertAllOrNothing(t, mutate, crashAt)
		})
	}
}

func upgradeTo110(
	rec *record.Record,
) error {
	return rec.Upgrade(candidate("1.1.0", "b"))
}

func stageAs110(
	rec *record.Record,
) error {
	return rec.Stage(candidate("1.1.0", "b"))
}

func assertAllOrNothing(
	t *testing.T,
	mutate func(*record.Record) error,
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
	_ domain.ExtensionID,
) (
	*record.Record,
	error,
) {
	return nil, errCrash
}

func (failingReads) Save(
	_ context.Context,
	_ record.Record,
) error {
	return errCrash
}

func (failingReads) Delete(
	_ context.Context,
	_ domain.ExtensionID,
) error {
	return errCrash
}

func released(
	id domain.ExtensionID,
	installID string,
) record.Record {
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
		id   domain.ExtensionID
		want string
	}{
		{"legacy", "install-1"},
		{"kept", "old"},
		{"failed", ""},
	}
	for _, tc := range tests {
		t.Run(string(tc.id), func(t *testing.T) {
			held, err := repo.Find(ctx, tc.id)
			require.NoError(t, err)
			assert.Equal(t, tc.want, held.InstallID)
		})
	}
	assert.Len(t, backend.facts, 1)
}

var errListed = errors.New("disk")

type unreadableTx struct {
	*fakeBackend
}

func (unreadableTx) FindAll(
	context.Context,
) (
	[]record.Record,
	error,
) {
	return nil, errListed
}

type unreadableStore struct {
	*fakeBackend
}

func (s unreadableStore) Atomically(
	_ context.Context,
	fn func(tx store.StoreTx[record.Record, domain.ExtensionID]) error,
) error {
	return fn(unreadableTx(s))
}

func TestRepositoryList(t *testing.T) {
	ctx := context.Background()
	backend := newBackend()
	repo := repositoryOn(backend)
	for _, id := range []domain.ExtensionID{"alpha", "beta"} {
		require.NoError(t, repo.Put(ctx, record.New(record.Candidate{ID: id})))
	}

	listed, err := repo.List(ctx)

	require.NoError(t, err)
	var ids []domain.ExtensionID
	for _, held := range listed {
		ids = append(ids, held.ID)
	}
	assert.ElementsMatch(t, []domain.ExtensionID{"alpha", "beta"}, ids)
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

	found, err := repo.Find(t.Context(), domain.ExtensionID("quill"))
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
