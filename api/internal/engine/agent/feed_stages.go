package agent

import (
	"context"

	threadport "github.com/char2cs/crowbar/api/internal/engine/agent/port/thread"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/feed/access"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/conversation"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/feed"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/handoff"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/telemetry"
)

type feedStages struct {
	telemetry  telemetry.Telemetry
	streaming  access.Streaming
	reading    access.Reading
	publishing access.Publishing
	frames     access.Frames
	briefing   conversation.Briefing
	windowing  conversation.Windowing
	handoff    handoff.Handoff
}

func newFeedStages(
	ctx context.Context,
	ports Ports,
	root *stages,
	presence threadport.Presence,
) feedStages {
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
		streaming:  streaming,
		reading:    reading,
		publishing: publishing,
		frames:     access.NewFrames(publishing),
		briefing:   briefing,
		windowing:  windowing,
		handoff:    handoff.NewHandoff(briefing, ports.PlacementTree, ports.HandoffTexts.Lineage()),
	}
}
