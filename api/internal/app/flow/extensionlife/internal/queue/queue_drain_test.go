package queue_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/entry"
	"github.com/char2cs/crowbar/api/internal/domain/extension/notice"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func TestDrainInstallsInVersionOrderPerID(t *testing.T) {
	t.Parallel()
	setup := newQueueRig()
	setup.files.entries = []entry.QueueEntry{
		packageEntry("b2", "beta", releaseTwo()),
		packageEntry("a2", "alpha", releaseTwo()),
		packageEntry("a1", "alpha", releaseOne()),
		packageEntry("a15", "alpha", releaseMid()),
	}

	require.NoError(t, setup.queue().Drain(context.Background()))

	assert.Equal(t, []string{
		"install a1",
		"discard a1",
		"install a15",
		"discard a15",
		"install a2",
		"discard a2",
		"install b2",
		"discard b2",
	}, setup.journal.steps)
}

func TestDrainMovesFailedFileAndRecordsTheReason(t *testing.T) {
	t.Parallel()
	setup := newQueueRig()
	setup.installer.installs["a1"] = errBoom
	setup.files.entries = []entry.QueueEntry{
		packageEntry("a1", "alpha", releaseOne()),
		packageEntry("a2", "alpha", releaseTwo()),
	}

	err := setup.queue().Drain(context.Background())

	require.ErrorIs(t, err, errBoom)
	assert.Equal(t, []string{
		"install a1",
		"quarantine a1",
		"failed alpha: boom",
		"install a2",
		"discard a2",
	}, setup.journal.steps)
}

func TestDrainQuarantinesInvalidFiles(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		entry entry.QueueEntry
		want  []string
	}{
		{
			name:  "known id",
			entry: entry.QueueEntry{Path: "p", ID: "alpha", Invalid: errBoom},
			want:  []string{"quarantine p", "failed alpha: boom"},
		},
		{
			name:  "unknown id",
			entry: entry.QueueEntry{Path: "p", Invalid: errBoom},
			want:  []string{"quarantine p"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			setup := newQueueRig()
			setup.files.entries = []entry.QueueEntry{tt.entry}

			err := setup.queue().Drain(context.Background())

			require.ErrorIs(t, err, errBoom)
			assert.Equal(t, tt.want, setup.journal.steps)
		})
	}
}

func TestDrainReportsAScanFailure(t *testing.T) {
	t.Parallel()
	setup := newQueueRig()
	setup.files.fail = errBoom

	require.ErrorIs(t, setup.queue().Drain(context.Background()), errBoom)
	assert.Empty(t, setup.journal.steps)
}

func TestDrainStopsWhenCancelled(t *testing.T) {
	t.Parallel()
	setup := newQueueRig()
	setup.files.entries = []entry.QueueEntry{packageEntry("a1", "alpha", releaseOne())}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	require.ErrorIs(t, setup.queue().Drain(ctx), context.Canceled)
	assert.Empty(t, setup.journal.steps)
}

func TestDrainUninstallRequestRespectsTheRecord(t *testing.T) {
	t.Parallel()
	matching := registry.Record{ID: "alpha", Desired: "disabled", Current: releaseOne()}
	enabled := registry.Record{ID: "alpha", Desired: "enabled", Current: releaseOne()}
	updated := registry.Record{ID: "alpha", Desired: "disabled", Current: releaseTwo()}
	tests := []struct {
		name    string
		held    *registry.Record
		sibling []entry.QueueEntry
		want    []string
	}{
		{name: "all three match", held: &matching, want: []string{"uninstall alpha", "discard u"}},
		{name: "now enabled", held: &enabled, want: []string{"discard u"}},
		{name: "different version", held: &updated, want: []string{"discard u"}},
		{name: "already gone", held: nil, want: []string{"discard u"}},
		{name: "a package for the id is queued", held: &matching, sibling: []entry.QueueEntry{packageEntry("a2", "alpha", releaseTwo())}, want: []string{"discard u", "install a2", "discard a2"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			setup := newQueueRig()
			setup.records.held["alpha"] = tt.held
			setup.files.entries = append([]entry.QueueEntry{uninstallEntry("u", "alpha", releaseOne())}, tt.sibling...)

			require.NoError(t, setup.queue().Drain(context.Background()))

			assert.Equal(t, tt.want, setup.journal.steps)
		})
	}
}

func TestDrainDiscardsARemovalThatLeftSecretsBehind(
	t *testing.T,
) {
	setup := newQueueRig()
	release := releaseOne()
	setup.records.held["alpha"] = &registry.Record{ID: "alpha", Current: release, Desired: entry.DesiredDisabled}
	setup.installer.uninstall = notice.SecretsRemain{Extension: "alpha", Entry: "entry.alpha"}
	setup.files.entries = []entry.QueueEntry{uninstallEntry("u", "alpha", release)}

	err := setup.queue().Drain(context.Background())

	require.ErrorAs(t, err, &notice.SecretsRemain{})
	assert.Equal(t, []string{"uninstall alpha", "discard u"}, setup.journal.steps)
}

func TestDrainUninstallFailureQuarantinesTheRequest(t *testing.T) {
	t.Parallel()
	setup := newQueueRig()
	setup.records.held["alpha"] = &registry.Record{ID: "alpha", Desired: "disabled", Current: releaseOne()}
	setup.installer.uninstall = errBoom
	setup.files.entries = []entry.QueueEntry{uninstallEntry("u", "alpha", releaseOne())}

	err := setup.queue().Drain(context.Background())

	require.ErrorIs(t, err, errBoom)
	assert.Equal(t, []string{"uninstall alpha", "quarantine u"}, setup.journal.steps)
}

func TestDrainUninstallReportsARecordLookupFailure(t *testing.T) {
	t.Parallel()
	setup := newQueueRig()
	setup.records.fail = errBoom
	setup.files.entries = []entry.QueueEntry{uninstallEntry("u", "alpha", releaseOne())}

	require.ErrorIs(t, setup.queue().Drain(context.Background()), errBoom)
	assert.Empty(t, setup.journal.steps)
}
