package feed

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/feedrole"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/telemetry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type Frames interface {
	FeedDelta(
		threadID string,
		delta ledger.FeedDelta,
	)
	Telemetry(
		threadID string,
		report thread.AliasModelTelemetry,
	)
	TelemetryGone(
		threadID string,
	)
}

type frames struct {
	feed      feedrole.Publishing
	publisher telemetry.Publisher
	now       func() time.Time
}

func NewFrames(
	feed feedrole.Publishing,
	publisher telemetry.Publisher,
	now func() time.Time,
) Frames {
	return &frames{feed: feed, publisher: publisher, now: now}
}

func (f *frames) FeedDelta(
	threadID string,
	delta ledger.FeedDelta,
) {
	f.feed.Delta(threadID, delta)
}

func (f *frames) Telemetry(
	threadID string,
	report thread.AliasModelTelemetry,
) {
	f.publisher.Publish(threadID, report, report.ObservedAt.UnixMicro())
}

func (f *frames) TelemetryGone(
	threadID string,
) {
	f.publisher.Retract(threadID, f.now().UnixMicro())
}
