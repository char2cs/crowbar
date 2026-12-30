package graph

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/ingest"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/stream"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/watch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lookup"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/relay"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

func linkIngest(
	ctx context.Context,
	ports port.Set,
	built *Built,
) {
	presence := lookup.NewPresence(built.Records.Get)
	built.Feeds = stream.NewFeedStages(
		ctx, ports.ChatTelemetry, ports.Ledger, ports.LedgerReader, ports.LedgerWindow, ports.Blobs,
		ports.PlacementTree, ports.HandoffTexts, built.Transcript.Turns, presence, &built.Watching,
	)
	built.Ingest = ingest.NewIngest(
		presence, lookup.NewDirs(built.Records.Get), ports.Ledger, ports.LedgerOwners, ports.LedgerDeadLetters,
		built.Transcript.Payloads, ports.BlobNaming, built.Feeds.Telemetry, built.Desk, built.Thread.Rename,
		built.Feeds.Frames, built.Sigils, built.Injections, ports.Paths, ports.Home,
		built.Live.Table, &built.Resuming, built.Live.Surfaces, built.Agents, built.Live.Locks,
	)
	built.Watching.Bind(built.Ingest.Watching)
	built.Termwait = watch.NewTermwait(
		built.Live.Table, ports.Ledger, ports.TerminalScreen, built.Lookup.Get, publishWait(built),
		built.Live.Locks, built.Ingest.Watching,
	)
}

func publishWait(
	built *Built,
) func(
	threadID string,
	wait terminal.Wait,
) {
	publish := relay.NewWaitPublisher(&built.Changes)
	return func(
		threadID string,
		wait terminal.Wait,
	) {
		publish(threadID, wait)
		built.Watch.Changed(threadID)
	}
}
