package snapshot

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/telemetry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

type Frames struct {
	feed      *Feed
	publisher TelemetryPublisher
	now       func() time.Time
}

func NewFrames(
	feed *Feed,
	publisher TelemetryPublisher,
	now func() time.Time,
) *Frames {
	return &Frames{feed: feed, publisher: publisher, now: now}
}

func (f *Frames) FeedDelta(
	threadID string,
	delta transcript.AliasLedgerFeedDelta,
) {
	f.feed.Delta(threadID, delta)
}

func (f *Frames) Telemetry(
	threadID string,
	report telemetry.Telemetry,
) {
	f.publisher.Publish(threadID, report, report.ObservedAt.UnixMicro())
}

func (f *Frames) TelemetryGone(
	threadID string,
) {
	f.publisher.Retract(threadID, f.now().UnixMicro())
}
