package agent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot"
)

const feedCapacity = 1024

type feedStages struct {
	telemetry     *snapshot.Telemetry
	fanout        *snapshot.Fanout
	feed          *snapshot.Feed
	frames        *snapshot.Frames
	conversations *snapshot.ConversationAssembler
	handoff       *snapshot.Handoff
}

func newFeedStages(
	ctx context.Context,
	ports Ports,
	root *stages,
	presence threadLookup,
) feedStages {
	fanout := snapshot.NewFanout(feedCapacity)
	feed := snapshot.NewFeed(
		presence,
		feedLedger{ledger: ports.Ledger, reader: ports.LedgerReader, window: ports.LedgerWindow},
		ports.Blobs,
		feedDrafts{root: root},
	)
	conversations := snapshot.NewConversationAssembler(
		presence,
		root.transcript.turns,
		ports.Ledger,
		ports.HandoffTexts.Wrapper(),
		ports.HandoffTexts.ResumeWrapper(),
	)
	return feedStages{
		telemetry:     snapshot.NewTelemetry(ctx, ports.ChatTelemetry),
		fanout:        fanout,
		feed:          feed,
		frames:        snapshot.NewFrames(feed, fanout, ports.Now),
		conversations: conversations,
		handoff:       snapshot.NewHandoff(conversations, ports.PlacementTree, ports.HandoffTexts.Lineage()),
	}
}
