package feed_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/feed"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/frame"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/internal/fixture/feedfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/internal/fixture/telemetryfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

type publishedTelemetry struct {
	threadID string
	report   *thread.AliasModelTelemetry
	revision int64
}

type recordingPublisher struct {
	published []publishedTelemetry
}

func (r *recordingPublisher) Publish(
	threadID string,
	report thread.AliasModelTelemetry,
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
	feedValue, _, _ := feedfix.NewFeed(nil)
	out, err := feedValue.Subscribe(t.Context(), "t1", 0, 0)
	require.NoError(t, err)
	<-out
	publisher := &recordingPublisher{}
	now := time.Unix(3_000, 0).UTC()
	frames := feed.NewFrames(feedValue, publisher, func() time.Time { return now })
	delta := transcript.AliasLedgerFeedDelta{ID: "m1", Stream: "answer", N: 1, Text: "a"}

	frames.FeedDelta("t1", delta)
	frames.Telemetry("t1", telemetryfix.Report())
	frames.TelemetryGone("t1")

	assert.Equal(t, frame.Frame{Type: frame.Delta, Delta: &delta}, <-out)
	rep := telemetryfix.Report()
	assert.Equal(t, []publishedTelemetry{
		{threadID: "t1", report: &rep, revision: rep.ObservedAt.UnixMicro()},
		{threadID: "t1", revision: now.UnixMicro()},
	}, publisher.published)
}
