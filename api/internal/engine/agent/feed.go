package agent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot"
)

type Feed struct {
	threads   *snapshot.Threads
	feed      *snapshot.Feed
	telemetry *snapshot.Telemetry
	handoff   *snapshot.Handoff
	surface   *lifecycle.CapabilitiesTelemetry
}

func newFeed(
	stage *stages,
) *Feed {
	return &Feed{
		threads:   stage.snapshot,
		feed:      stage.feeds.feed,
		telemetry: stage.feeds.telemetry,
		handoff:   stage.feeds.handoff,
		surface:   stage.capabilities.telemetry,
	}
}

func (f *Feed) Snapshot(
	ctx context.Context,
	threadID string,
) (
	ThreadSnapshot,
	error,
) {
	return f.threads.Get(ctx, threadID)
}

func (f *Feed) Subscribe(
	ctx context.Context,
	threadID string,
	since int64,
	windowBytes int64,
) (
	<-chan Frame,
	error,
) {
	return f.feed.Subscribe(ctx, threadID, since, windowBytes)
}

func (f *Feed) Telemetry(
	ctx context.Context,
	threadID string,
) (
	Telemetry,
	bool,
) {
	if !f.surface.TelemetryOnChatSurface(ctx, threadID) {
		return Telemetry{}, false
	}
	return f.telemetry.Get(threadID)
}

func (f *Feed) Handoff(
	ctx context.Context,
	threadID string,
) (
	string,
	error,
) {
	return f.handoff.AssembleHandoff(ctx, threadID)
}

func (f *Feed) Rows(
	ctx context.Context,
	threadID string,
	before int64,
	bytes int64,
) (
	RowsPage,
	error,
) {
	return f.feed.Rows(ctx, threadID, before, bytes)
}

func (f *Feed) Row(
	ctx context.Context,
	threadID string,
	seq int64,
) (
	ledger.Row,
	error,
) {
	return f.feed.Row(ctx, threadID, seq)
}

func (f *Feed) Blob(
	ctx context.Context,
	threadID string,
	ref string,
) (
	[]byte,
	error,
) {
	return f.feed.Blob(ctx, threadID, ref)
}
