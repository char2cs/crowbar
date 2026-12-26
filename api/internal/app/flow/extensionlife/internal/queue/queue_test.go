package queue_test

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/entry"
	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/queue"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const queueFolder = "incoming"

var errBoom = errors.New("boom")

type journal struct {
	steps []string
}

func (j *journal) add(
	step string,
) {
	j.steps = append(j.steps, step)
}

type fakeQueueFiles struct {
	entries    []entry.QueueEntry
	fail       error
	folderFail error
}

func (f *fakeQueueFiles) Pending(
	_ context.Context,
) (
	[]entry.QueueEntry,
	error,
) {
	return append([]entry.QueueEntry(nil), f.entries...), f.fail
}

func (f *fakeQueueFiles) Folder() (
	dir string,
	err error,
) {
	return queueFolder, f.folderFail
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
	extension.InstallResult,
	error,
) {
	f.journal.add("install " + path)
	return &registry.Record{}, extension.Installed, f.installs[path]
}

func (f *fakeQueueInstaller) Uninstall(
	_ context.Context,
	id extension.ID,
) error {
	f.journal.add("uninstall " + id.String())
	return f.uninstall
}

type fakeQueueRecords struct {
	held map[extension.ID]*registry.Record
	fail error
}

func (f *fakeQueueRecords) Find(
	_ context.Context,
	id extension.ID,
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
	id extension.ID,
	reason string,
) error {
	f.journal.add("failed " + id.String() + ": " + reason)
	return nil
}

type fakeQueueChanges struct {
	signals chan struct{}
	folder  string
	fail    error
}

func (f *fakeQueueChanges) Arrivals(
	_ context.Context,
	dir string,
) (
	signals <-chan struct{},
	err error,
) {
	f.folder = dir
	return f.signals, f.fail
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
		records:   &fakeQueueRecords{held: map[extension.ID]*registry.Record{}},
		changes:   &fakeQueueChanges{signals: make(chan struct{})},
	}
}

func (r *queueRig) queue() queue.Drainer {
	return queue.New(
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
	id extension.ID,
	release registry.Release,
) entry.QueueEntry {
	return entry.QueueEntry{
		Path:    path,
		Kind:    entry.QueuedPackage,
		ID:      id,
		Release: release,
	}
}

func uninstallEntry(
	path string,
	id extension.ID,
	release registry.Release,
) entry.QueueEntry {
	request := packageEntry(path, id, release)
	request.Kind = entry.QueuedUninstall
	return request
}
