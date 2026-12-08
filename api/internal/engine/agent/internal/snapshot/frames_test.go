package snapshot_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot"
)

type publishedTelemetry struct {
	threadID string
	report   *model.Telemetry
	revision int64
}

type recordingPublisher struct {
	published []publishedTelemetry
}

func (r *recordingPublisher) Publish(
	threadID string,
	report model.Telemetry,
	revision int64,
) {
	r.published = append(r.published, publishedTelemetry{threadID: threadID, report: &report, revision: revision})
}

func (r *recordingPublisher) Retract(
	threadID string,
	revision int64,
) {
	r.published = append(r.published, publishedTelemetry{threadID: threadID, revision: revision})
}

func TestFramesRouteDeltasToTheFeedAndTelemetryToThePublisher(t *testing.T) {
	feed, _, _ := newFeed(nil)
	out, err := feed.Subscribe(t.Context(), "t1", 0, 0)
	require.NoError(t, err)
	<-out
	publisher := &recordingPublisher{}
	now := time.Unix(3_000, 0).UTC()
	frames := snapshot.NewFrames(feed, publisher, func() time.Time { return now })
	delta := ledger.FeedDelta{ID: "m1", Stream: "answer", N: 1, Text: "a"}

	frames.FeedDelta("t1", delta)
	frames.Telemetry("t1", report())
	frames.TelemetryGone("t1")

	assert.Equal(t, snapshot.Frame{Type: snapshot.FrameDelta, Delta: &delta}, <-out)
	rep := report()
	assert.Equal(t, []publishedTelemetry{
		{threadID: "t1", report: &rep, revision: rep.ObservedAt.UnixMicro()},
		{threadID: "t1", revision: now.UnixMicro()},
	}, publisher.published)
}
