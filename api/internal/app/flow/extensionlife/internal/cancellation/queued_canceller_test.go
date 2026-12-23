package cancellation_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/cancellation"
	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/entry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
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

type fakeQueueFiles struct {
	entries []entry.QueueEntry
	fail    error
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
	return "incoming", nil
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

type rig struct {
	journal *journal
	files   *fakeQueueFiles
	settler *fakeQueueSettler
}

func newRig() *rig {
	steps := &journal{}
	return &rig{
		journal: steps,
		files:   &fakeQueueFiles{},
		settler: &fakeQueueSettler{journal: steps},
	}
}

func releaseOne() registry.Release { return registry.Release{Version: "1.0.0", Digest: "d1"} }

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

func TestCancelDiscardsOnlyThatIDsUninstallRequests(t *testing.T) {
	t.Parallel()
	setup := newRig()
	setup.files.entries = []entry.QueueEntry{
		uninstallEntry("u-alpha", "alpha", releaseOne()),
		uninstallEntry("u-beta", "beta", releaseOne()),
		packageEntry("a1", "alpha", releaseOne()),
		{Path: "bad", ID: "alpha", Kind: entry.QueuedUninstall, Invalid: errBoom},
	}

	canceller := cancellation.New(setup.files, setup.settler)
	require.NoError(t, canceller.Cancel(context.Background(), extension.ID("alpha")))

	assert.Equal(t, []string{"discard u-alpha"}, setup.journal.steps)
}

func TestCancelReportsAScanFailure(t *testing.T) {
	t.Parallel()
	setup := newRig()
	setup.files.fail = errBoom

	canceller := cancellation.New(setup.files, setup.settler)
	require.ErrorIs(t, canceller.Cancel(context.Background(), "alpha"), errBoom)
}
