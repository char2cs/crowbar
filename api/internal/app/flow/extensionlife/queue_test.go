package extensionlife_test

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type fakeQueueFiles struct {
	entries []extensionlife.QueueEntry
	fail    error
}

func (f *fakeQueueFiles) Pending(
	_ context.Context,
) (
	[]extensionlife.QueueEntry,
	error,
) {
	return append([]extensionlife.QueueEntry(nil), f.entries...), f.fail
}

type fakeQueueSettler struct {
	journal *journal
	fail    error
}

func (f *fakeQueueSettler) Discard(
	path string,
) error {
	f.journal.add("discard " + path)
	return f.fail
}

func (f *fakeQueueSettler) Quarantine(
	path string,
) error {
	f.journal.add("quarantine " + path)
	return f.fail
}

type fakeQueueInstaller struct {
	journal   *journal
	installs  map[string]error
	uninstall error
}

func (f *fakeQueueInstaller) Install(
	_ context.Context,
	path string,
) (
	*registry.Record,
	error,
) {
	f.journal.add("install " + path)
	return &registry.Record{}, f.installs[path]
}

func (f *fakeQueueInstaller) Uninstall(
	_ context.Context,
	id domain.ExtensionID,
) error {
	f.journal.add("uninstall " + id.String())
	return f.uninstall
}

type fakeQueueRecords struct {
	held map[domain.ExtensionID]*registry.Record
	fail error
}

func (f *fakeQueueRecords) Find(
	_ context.Context,
	id domain.ExtensionID,
) (
	*registry.Record,
	error,
) {
	return f.held[id], f.fail
}

type fakeQueueFailures struct {
	journal *journal
}

func (f *fakeQueueFailures) Fail(
	_ context.Context,
	id domain.ExtensionID,
	reason string,
) error {
	f.journal.add("failed " + id.String() + ": " + reason)
	return nil
}

type fakeQueueChanges struct {
	signals chan struct{}
}

func (f *fakeQueueChanges) Changes(
	_ context.Context,
) <-chan struct{} {
	return f.signals
}

type queueRig struct {
	journal   *journal
	files     *fakeQueueFiles
	settler   *fakeQueueSettler
	installer *fakeQueueInstaller
	records   *fakeQueueRecords
	changes   *fakeQueueChanges
}

func newQueueRig() *queueRig {
	steps := &journal{}
	return &queueRig{
		journal:   steps,
		files:     &fakeQueueFiles{},
		settler:   &fakeQueueSettler{journal: steps},
		installer: &fakeQueueInstaller{journal: steps, installs: map[string]error{}},
		records:   &fakeQueueRecords{held: map[domain.ExtensionID]*registry.Record{}},
		changes:   &fakeQueueChanges{signals: make(chan struct{})},
	}
}

func (r *queueRig) queue() *extensionlife.Queue {
	return extensionlife.NewQueue(
		r.files,
		r.settler,
		r.installer,
		r.records,
		&fakeQueueFailures{journal: r.journal},
		r.changes,
	)
}

func releaseOne() registry.Release { return registry.Release{Version: "1.0.0", Digest: "d1"} }

func releaseMid() registry.Release { return registry.Release{Version: "1.5.0", Digest: "d15"} }

func releaseTwo() registry.Release { return registry.Release{Version: "2.0.0", Digest: "d2"} }

func packageEntry(
	path string,
	id domain.ExtensionID,
	release registry.Release,
) extensionlife.QueueEntry {
	return extensionlife.QueueEntry{
		Path:    path,
		Kind:    extensionlife.QueuedPackage,
		ID:      id,
		Release: release,
	}
}

func uninstallEntry(
	path string,
	id domain.ExtensionID,
	release registry.Release,
) extensionlife.QueueEntry {
	entry := packageEntry(path, id, release)
	entry.Kind = extensionlife.QueuedUninstall
	return entry
}
