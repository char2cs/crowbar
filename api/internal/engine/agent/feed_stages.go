package agent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/conversation"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/feed"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/handoff"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/telemetry"
)

const feedCapacity = 1024

type feedStages struct {
	telemetry     *telemetry.Telemetry
	fanout        *telemetry.Fanout
	feed          *feed.Feed
	frames        *feed.Frames
	conversations *conversation.Assembler
	handoff       *handoff.Handoff
}

func newFeedStages(
	ctx context.Context,
	ports Ports,
	root *stages,
	presence threadLookup,
) feedStages {
	fanout := telemetry.NewFanout(feedCapacity)
	feedValue := feed.NewFeed(
		presence,
		feedLedger{ledger: ports.Ledger, reader: ports.LedgerReader, window: ports.LedgerWindow},
		ports.Blobs,
		feedDrafts{root: root},
	)
	conversations := conversation.NewAssembler(
		presence,
		root.transcript.turns,
		ports.Ledger,
		ports.HandoffTexts.Wrapper(),
		ports.HandoffTexts.ResumeWrapper(),
	)
	return feedStages{
		telemetry:     telemetry.NewTelemetry(ctx, ports.ChatTelemetry),
		fanout:        fanout,
		feed:          feedValue,
		frames:        feed.NewFrames(feedValue, fanout, ports.Now),
		conversations: conversations,
		handoff:       handoff.NewHandoff(conversations, ports.PlacementTree, ports.HandoffTexts.Lineage()),
	}
}
