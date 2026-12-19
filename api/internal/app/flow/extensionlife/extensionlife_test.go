package extensionlife_test

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife"
	extensionuse "github.com/char2cs/crowbar/api/internal/app/usecase/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const extensionID = extension.ID("flow")

var (
	_ extensionlife.QueueInstaller     = (*extensionlife.Extensionlife)(nil)
	_ extensionlife.ReconcileUninstall = (*extensionlife.Extensionlife)(nil)
	_ extensionuse.Installer           = (*extensionlife.Extensionlife)(nil)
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
	journal *journal
	record  *registry.Record
	fail    error
}

func (f *fakePackages) Install(
	_ context.Context,
	path string,
) (
	*registry.Record,
	error,
) {
	f.journal.add("install " + path)
	return f.record, f.fail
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

type fakePower struct {
	journal *journal
	fail    error
}

func (f *fakePower) Enable(
	_ context.Context,
	id extension.ID,
) error {
	f.journal.add("enable " + id.String())
	return f.fail
}

func (f *fakePower) Disable(
	_ context.Context,
	id extension.ID,
) error {
	f.journal.add("disable " + id.String())
	return f.fail
}

func (f *fakePower) Restart(
	id extension.ID,
) {
	f.journal.add("restart " + id.String())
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

type rig struct {
	journal  *journal
	packages *fakePackages
	cancel   *fakeCancel
	power    *fakePower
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
		power:    &fakePower{journal: steps},
		spaces:   &fakeSpaces{spaces: []space.Space{{ID: "s1"}, {ID: "s2"}}},
		folders:  &fakeFolders{journal: steps},
		settings: &fakeSettings{journal: steps},
		storage:  &fakePurger{journal: steps, name: "storage"},
		secrets:  &fakePurger{journal: steps, name: "secrets"},
	}
}

func (r *rig) life() *extensionlife.Extensionlife {
	return extensionlife.New(r.packages, r.cancel, r.power, r.spaces, r.folders, r.settings, r.storage, r.secrets)
}
