package installation_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/installation"
	queueport "github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/queue/port"
	reconcilerport "github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/reconciler/port"
	usecaseinstallation "github.com/char2cs/crowbar/api/internal/app/usecase/extension/installation"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/extension/notice"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const extensionID = extension.ID("flow")

var (
	_ queueport.QueueInstaller          = installation.Installer(nil)
	_ reconcilerport.ReconcileUninstall = installation.Installer(nil)
	_ usecaseinstallation.Installer     = installation.Installer(nil)
)

var errBoom = errors.New("boom")

type journal struct {
	steps []string
}

func (j *journal) add(
	step string,
) {
	j.steps = append(j.steps, step)
}

type fakePackages struct {
	result  extension.InstallResult
	journal *journal
	record  *registry.Record
	fail    error
	never   bool
	unread  error
}

func (f *fakePackages) NeverHeldSecrets(
	context.Context,
	extension.ID,
) (
	bool,
	error,
) {
	return f.never, f.unread
}

func (f *fakePackages) Install(
	_ context.Context,
	path string,
) (
	*registry.Record,
	extension.InstallResult,
	error,
) {
	f.journal.add("install " + path)
	return f.record, f.result, f.fail
}

func (f *fakePackages) Accept(
	_ context.Context,
	id extension.ID,
	decision registry.Decision,
) error {
	f.journal.add("accept " + id.String() + " by " + decision.Client)
	return f.fail
}

func (f *fakePackages) BeginRemoval(
	_ context.Context,
	id extension.ID,
) error {
	f.journal.add("begin " + id.String())
	return f.fail
}

func (f *fakePackages) Remove(
	_ context.Context,
	id extension.ID,
) error {
	f.journal.add("remove " + id.String())
	return f.fail
}

type fakeCancel struct {
	journal *journal
	fail    error
}

func (f *fakeCancel) Cancel(
	_ context.Context,
	id extension.ID,
) error {
	f.journal.add("cancel " + id.String())
	return f.fail
}

type fakeSpaces struct {
	spaces []space.Space
	fail   error
}

func (f fakeSpaces) List(
	_ context.Context,
) (
	[]space.Space,
	error,
) {
	return f.spaces, f.fail
}

type fakeFolders struct {
	journal *journal
	detach  error
	sweep   error
	working threadview.Working
}

func (f *fakeFolders) DetachAllOf(
	_ context.Context,
	spaceID string,
	owner domainfolder.Owner,
) (
	tree.Tree,
	error,
) {
	f.journal.add("detach " + spaceID + " " + owner.String())
	return tree.Tree{}, f.detach
}

func (f *fakeFolders) DeleteEmptyOf(
	_ context.Context,
	spaceID string,
	owner domainfolder.Owner,
	working threadview.Working,
) (
	tree.Tree,
	error,
) {
	f.journal.add("sweep " + spaceID + " " + owner.String())
	f.working = working
	return tree.Tree{}, f.sweep
}

type fakeSettings struct {
	journal *journal
	values  []domainsetting.Value
	list    error
	remove  error
}

func (f *fakeSettings) ListByPrefix(
	_ context.Context,
	_ extension.ID,
) (
	[]domainsetting.Value,
	error,
) {
	return f.values, f.list
}

func (f *fakeSettings) Delete(
	_ context.Context,
	key domainsetting.Key,
) error {
	f.journal.add("setting " + key.String())
	return f.remove
}

type fakePurger struct {
	journal *journal
	name    string
	fail    error
}

func (f *fakePurger) Purge(
	_ context.Context,
	id extension.ID,
) error {
	f.journal.add(f.name + " " + id.String())
	return f.fail
}

type fakeChats struct {
	journal *journal
}

func (f fakeChats) HaltOwned(
	_ context.Context,
	id extension.ID,
) error {
	f.journal.add("halt the chats of " + id.String())
	return nil
}

type rig struct {
	journal  *journal
	packages *fakePackages
	cancel   *fakeCancel
	spaces   *fakeSpaces
	folders  *fakeFolders
	settings *fakeSettings
	storage  *fakePurger
	secrets  *fakePurger
}

func newRig() *rig {
	steps := &journal{}
	return &rig{
		journal:  steps,
		packages: &fakePackages{journal: steps, record: &registry.Record{ID: extensionID}},
		cancel:   &fakeCancel{journal: steps},
		spaces:   &fakeSpaces{spaces: []space.Space{{ID: "s1"}, {ID: "s2"}}},
		folders:  &fakeFolders{journal: steps},
		settings: &fakeSettings{journal: steps},
		storage:  &fakePurger{journal: steps, name: "storage"},
		secrets:  &fakePurger{journal: steps, name: "secrets"},
	}
}

func (r *rig) life() installation.Installer {
	return installation.New(r.packages, r.cancel, r.spaces, r.folders, r.settings, r.storage, r.secrets, fakeChats{journal: r.journal})
}

func TestInstallReturnsTheRecord(t *testing.T) {
	t.Parallel()
	setup := newRig()
	setup.packages.result = extension.Updated

	got, result, err := setup.life().Install(context.Background(), "a.crowbar-ext")

	require.NoError(t, err)
	assert.Same(t, setup.packages.record, got)
	assert.Equal(t, extension.Updated, result)
	assert.Equal(t, []string{"install a.crowbar-ext", "cancel flow"}, setup.journal.steps)
}

func TestInstallWrapsTheEngineFailure(t *testing.T) {
	t.Parallel()
	setup := newRig()
	setup.packages.fail = errBoom

	got, result, err := setup.life().Install(context.Background(), "a.crowbar-ext")

	require.ErrorIs(t, err, errBoom)
	assert.Nil(t, got)
	assert.Empty(t, result)
	assert.Equal(t, []string{"install a.crowbar-ext"}, setup.journal.steps)
}

func TestInstallReportsACancelFailure(t *testing.T) {
	t.Parallel()
	setup := newRig()
	setup.cancel.fail = errBoom

	got, result, err := setup.life().Install(context.Background(), "a.crowbar-ext")

	require.ErrorIs(t, err, errBoom)
	assert.Same(t, setup.packages.record, got)
	assert.Empty(t, result)
}

func TestUninstallRemovesTheRecordAfterTheCleanup(t *testing.T) {
	t.Parallel()
	setup := newRig()
	setup.settings.values = []domainsetting.Value{{Key: "flow.a"}}

	require.NoError(t, setup.life().Uninstall(context.Background(), extensionID))

	assert.Equal(t, []string{
		"begin flow",
		"halt the chats of flow",
		"detach s1 flow",
		"sweep s1 flow",
		"detach s2 flow",
		"sweep s2 flow",
		"setting flow.a",
		"storage flow",
		"secrets flow",
		"remove flow",
	}, setup.journal.steps)
}

func TestUninstallRemovesAnExtensionWhoseSecretsCannotBeErased(
	t *testing.T,
) {
	t.Parallel()
	setup := newRig()
	setup.secrets.fail = notice.SecretsRemain{Extension: extensionID, Entry: "entry.flow"}

	err := setup.life().Uninstall(context.Background(), extensionID)

	require.ErrorAs(t, err, &notice.SecretsRemain{})
	assert.Equal(t, "remove flow", setup.journal.steps[len(setup.journal.steps)-1])
}

func TestUninstallLeavesTheKeyringAloneForAnExtensionThatNeverAskedForSecrets(
	t *testing.T,
) {
	t.Parallel()
	setup := newRig()
	setup.packages.never = true

	require.NoError(t, setup.life().Uninstall(context.Background(), extensionID))

	assert.NotContains(t, setup.journal.steps, "secrets flow")
}

func TestUninstallKeepsTheRecordWhenTheSecretGrantCannotBeRead(
	t *testing.T,
) {
	t.Parallel()
	setup := newRig()
	setup.packages.unread = errBoom

	require.ErrorIs(t, setup.life().Uninstall(context.Background(), extensionID), errBoom)

	assert.NotContains(t, setup.journal.steps, "remove flow")
}

func TestUninstallRefusedTouchesNothingElse(t *testing.T) {
	t.Parallel()
	setup := newRig()
	setup.packages.fail = errBoom

	err := setup.life().Uninstall(context.Background(), extensionID)

	require.ErrorIs(t, err, errBoom)
	assert.Equal(t, []string{"begin flow"}, setup.journal.steps)
}

func TestUninstallKeepsGoingAfterEachFailure(t *testing.T) {
	t.Parallel()
	full := []string{
		"begin flow",
		"halt the chats of flow",
		"detach s1 flow",
		"sweep s1 flow",
		"detach s2 flow",
		"sweep s2 flow",
		"storage flow",
		"secrets flow",
	}
	tests := []struct {
		name string
		fail func(r *rig)
		want []string
	}{
		{"spaces", func(r *rig) { r.spaces.fail = errBoom }, []string{"begin flow", "halt the chats of flow", "storage flow", "secrets flow"}},
		{"detach", func(r *rig) { r.folders.detach = errBoom }, []string{"begin flow", "halt the chats of flow", "detach s1 flow", "detach s2 flow", "storage flow", "secrets flow"}},
		{"sweep", func(r *rig) { r.folders.sweep = errBoom }, full},
		{"settings list", func(r *rig) { r.settings.list = errBoom }, full},
		{"storage", func(r *rig) { r.storage.fail = errBoom }, full},
		{"secrets", func(r *rig) { r.secrets.fail = errBoom }, full},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			setup := newRig()
			tt.fail(setup)

			err := setup.life().Uninstall(context.Background(), extensionID)

			require.ErrorIs(t, err, errBoom)
			assert.Equal(t, tt.want, setup.journal.steps)
		})
	}
}

func TestUninstallSweepsWithNoWorkingThread(t *testing.T) {
	t.Parallel()
	setup := newRig()

	require.NoError(t, setup.life().Uninstall(context.Background(), extensionID))

	require.NotNil(t, setup.folders.working)
	assert.False(t, setup.folders.working.IsWorking(thread.ID("thread")))
}
