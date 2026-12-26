package stream

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/late"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/chatlog"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/intake"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/blob"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/placement"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/prompt"
	telemetryport "github.com/char2cs/crowbar/api/internal/engine/agent/port/telemetry"
	threadport "github.com/char2cs/crowbar/api/internal/engine/agent/port/thread"
	windowport "github.com/char2cs/crowbar/api/internal/engine/agent/port/window"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/feed/access"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/conversation"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/feed"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/handoff"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/telemetry"
)

type FeedStages struct {
	Telemetry  telemetry.Telemetry
	Streaming  access.Streaming
	Reading    access.Reading
	Publishing access.Publishing
	Frames     access.Frames
	Briefing   conversation.Briefing
	Windowing  conversation.Windowing
	Handoff    handoff.Handoff
}

func NewFeedStages(
	ctx context.Context,
	reports telemetryport.Chat,
	ledger ledgerport.Ledger,
	reader ledgerport.Reader,
	window windowport.Trimmer,
	blobs blob.Store,
	tree placement.Tree,
	texts prompt.Handoff,
	turns chatlog.ReadTurns,
	presence threadport.Presence,
	watching *late.Late[intake.Watching],
) FeedStages {
	streaming, reading, publishing := feed.NewFeed(
		presence,
		feedLedger{ledger: ledger, reader: reader, window: window},
		blobs,
		feedDrafts{watching: watching},
	)
	briefing, windowing := conversation.NewAssembler(
		presence,
		turns,
		ledger,
		texts.Wrapper(),
		texts.ResumeWrapper(),
	)
	return FeedStages{
		Telemetry:  telemetry.NewTelemetry(ctx, reports),
		Streaming:  streaming,
		Reading:    reading,
		Publishing: publishing,
		Frames:     access.NewFrames(publishing),
		Briefing:   briefing,
		Windowing:  windowing,
		Handoff:    handoff.NewHandoff(briefing, tree, texts.Lineage()),
	}
}
