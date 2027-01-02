package record_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/eventstore"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/permission"
	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/creator"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/starter"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store"

	"github.com/char2cs/crowbar/api/internal/domain/setting"
)

const (
	claude    = "claude"
	folderDir = "/space/wt"
)

type silentOutbox struct{}

func (silentOutbox) Emit(
	context.Context,
	any,
	event.Fact,
) error {
	return nil
}

type onePlacement struct{}

func (onePlacement) Standing(
	context.Context,
	domainthread.ID,
) (
	*folder.Placement,
	error,
) {
	return nil, nil
}

func (onePlacement) Place(
	context.Context,
	string,
	domainthread.ID,
	folder.Placement,
) error {
	return nil
}

func (onePlacement) Put(
	context.Context,
	string,
	domainthread.ID,
	folder.Placement,
) error {
	return nil
}

func (onePlacement) Path(
	context.Context,
	string,
) (
	string,
	error,
) {
	return folderDir, nil
}

func (onePlacement) State(
	context.Context,
	string,
) (
	folder.State,
	error,
) {
	return folder.Ready(), nil
}

func (onePlacement) Owner(
	context.Context,
	string,
) (
	string,
	error,
) {
	return "", nil
}

type storedLevel string

func (s storedLevel) Get(
	context.Context,
) (
	string,
	error,
) {
	return string(s), nil
}

type everyProvider struct{}

func (everyProvider) RequireEnabled(
	context.Context,
	string,
) error {
	return nil
}

func newThreads(
	t *testing.T,
	level string,
) *thread.Thread {
	t.Helper()
	path := filepath.Join(t.TempDir(), "agent.db")
	gormDB, err := sqlite.OpenDB(path)
	require.NoError(t, err)
	db, err := gormDB.DB()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	events, err := eventstore.NewEventStore(path)
	require.NoError(t, err)
	snapshots, err := eventstore.NewSnapshotStore(path)
	require.NoError(t, err)
	records, err := store.New(t.Context(), db, events, snapshots, silentOutbox{}, func(
		context.Context,
		string,
		error,
	) {
	}, unplaced{})
	require.NoError(t, err)
	t.Cleanup(func() { _ = records.Shutdown(context.WithoutCancel(t.Context())) })
	var prompts starter.Prompts
	return record.NewThreadStage(
		records, presence.NewRunning(), onePlacement{}, onePlacement{}, nil, nil, nil,
		storedLevel(level), descriptor.New(t.TempDir()), permission.NewLevels(setting.PermissionLevels()), everyProvider{},
		prompts, nil, nil, nil, nil, nil, ignored, time.Now,
	)
}

func ignored(
	context.Context,
	string,
) {
}

func create(
	t *testing.T,
	threads *thread.Thread,
	providerID string,
) modelrecord.Record {
	t.Helper()
	created, err := threads.Create(t.Context(), creator.Spec{
		ID: "t1", SpaceID: "s1", Folder: "f1", ProviderID: providerID,
	})
	require.NoError(t, err)
	return created
}

func TestThreadStage_CreatingAThreadPlacesItWhereItsFolderIs(t *testing.T) {
	created := create(t, newThreads(t, "full-auto"), claude)

	assert.Equal(t, folderDir, created.Cwd)
	assert.Equal(t, "t1", created.ID)
}

type unplaced struct{}

func (unplaced) OwnerOf(
	context.Context,
	domainthread.ID,
) (
	extension.ID,
	error,
) {
	return "", nil
}

func (unplaced) FolderOf(
	context.Context,
	domainthread.ID,
) (
	string,
	error,
) {
	return "", nil
}
