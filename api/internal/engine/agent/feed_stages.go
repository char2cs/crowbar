package agent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/conversation"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/feed"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/feedrole"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/handoff"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/telemetry"
)

const feedCapacity = 1024

type feedStages struct {
	telemetry  telemetry.Telemetry
	fanout     telemetry.Fanout
	streaming  feedrole.Streaming
	reading    feedrole.Reading
	publishing feedrole.Publishing
	frames     feed.Frames
	briefing   conversation.Briefing
	windowing  conversation.Windowing
	handoff    handoff.Handoff
}

func newFeedStages(
	ctx context.Context,
	ports Ports,
	root *stages,
	presence threadLookup,
) feedStages {
	fanout, publisher := telemetry.NewFanout(feedCapacity)
	streaming, reading, publishing := feed.NewFeed(
		presence,
		feedLedger{ledger: ports.Ledger, reader: ports.LedgerReader, window: ports.LedgerWindow},
		ports.Blobs,
		feedDrafts{root: root},
	)
	briefing, windowing := conversation.NewAssembler(
		presence,
		root.transcript.turns,
		ports.Ledger,
		ports.HandoffTexts.Wrapper(),
		ports.HandoffTexts.ResumeWrapper(),
	)
	return feedStages{
		telemetry:  telemetry.NewTelemetry(ctx, ports.ChatTelemetry),
		fanout:     fanout,
		streaming:  streaming,
		reading:    reading,
		publishing: publishing,
		frames:     feed.NewFrames(publishing, publisher, ports.Now),
		briefing:   briefing,
		windowing:  windowing,
		handoff:    handoff.NewHandoff(briefing, ports.PlacementTree, ports.HandoffTexts.Lineage()),
	}
}
