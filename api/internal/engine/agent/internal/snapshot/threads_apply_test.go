package snapshot_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/phase"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

func TestThreadsChangedPublishesTheRecordWithAGrowingVersion(t *testing.T) {
	o := newOwner(record.Record{ID: "t1"})
	first, err := o.threads.Get(t.Context(), "t1")
	require.NoError(t, err)

	o.threads.Changed(t.Context(), snapshot.ThreadChange{
		ThreadID: "t1", Record: record.Record{Title: "renamed", SpaceID: "s1"}, Version: 2,
	})
	o.threads.Changed(t.Context(), snapshot.ThreadChange{
		ThreadID: "t1", Record: record.Record{Title: "again"}, Version: 3,
	})

	published := o.rec.last(t)
	assert.False(t, published.Deleted)
	assert.Equal(t, "t1", published.Thread.Record.ID)
	assert.Equal(t, "again", published.Thread.Record.Title)
	assert.Equal(t, first.Version+2, published.Thread.Version)
	got, err := o.threads.Get(t.Context(), "t1")
	require.NoError(t, err)
	assert.Equal(t, published.Thread.Version, got.Version)
}

func TestThreadsChangedStaleVersionStillAnnouncesButKeepsTheNewerRecord(t *testing.T) {
	o := newOwner()
	o.threads.Changed(t.Context(), snapshot.ThreadChange{
		ThreadID: "t1", Record: record.Record{Title: "new"}, Version: 5,
	})

	o.threads.Changed(t.Context(), snapshot.ThreadChange{
		ThreadID: "t1", Record: record.Record{Title: "old"}, Version: 4,
	})

	assert.Equal(t, 2, o.rec.count())
	assert.Equal(t, "new", o.rec.last(t).Thread.Record.Title)
}

func TestThreadsChangedForgottenAnnouncesDeletionOnceAndIgnoresLaterChanges(t *testing.T) {
	o := newOwner(record.Record{ID: "t1", SpaceID: "s1"})
	o.threads.Changed(t.Context(), snapshot.ThreadChange{ThreadID: "t1", Record: record.Record{SpaceID: "s1"}, Version: 1})

	o.threads.Changed(t.Context(), snapshot.ThreadChange{
		ThreadID: "t1", Record: record.Record{SpaceID: "s1"}, Forgotten: true,
	})
	announced := o.rec.count()
	deleted := o.rec.last(t)
	o.threads.Changed(t.Context(), snapshot.ThreadChange{ThreadID: "t1", Record: record.Record{Title: "late"}, Version: 9})
	o.threads.Touch(t.Context(), "t1")

	assert.True(t, deleted.Deleted)
	assert.Equal(t, record.Record{ID: "t1", SpaceID: "s1"}, deleted.Thread.Record)
	assert.Equal(t, announced, o.rec.count())
}

func TestThreadsTouchAnnouncesTheCurrentView(t *testing.T) {
	o := newOwner(record.Record{ID: "t1"})
	o.runtime.phases["t1"] = phase.PhaseStopping

	o.threads.Touch(t.Context(), "t1")

	require.Equal(t, 1, o.rec.count())
	assert.Equal(t, phase.PhaseStopping, o.rec.last(t).Thread.Phase)
}

func TestThreadsTouchAnnouncesNothingForAnEmptyOrUnknownThread(t *testing.T) {
	for _, threadID := range []string{"", "nope"} {
		o := newOwner(record.Record{ID: "t1"})

		o.threads.Touch(t.Context(), threadID)

		assert.Zero(t, o.rec.count())
	}
}
