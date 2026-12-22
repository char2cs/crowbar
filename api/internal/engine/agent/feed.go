package agent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/graph"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/capability"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/feed/access"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/handoff"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/store"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/telemetry"
)

type Feed struct {
	threads   store.Threads
	streaming access.Streaming
	reading   access.Reading
	telemetry telemetry.Telemetry
	handoff   handoff.Handoff
	surface   capability.Telemetry
}

func newFeed(
	stage *graph.Built,
) *Feed {
	return &Feed{
		threads:   stage.Snapshot.Threads,
		streaming: stage.Feeds.Streaming,
		reading:   stage.Feeds.Reading,
		telemetry: stage.Feeds.Telemetry,
		handoff:   stage.Feeds.Handoff,
		surface:   stage.Capabilities.Telemetry,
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
	return f.streaming.Subscribe(ctx, threadID, since, windowBytes)
}

func (f *Feed) Telemetry(
	threadID string,
) (
	Telemetry,
	bool,
) {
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
	return f.reading.Rows(ctx, threadID, before, bytes)
}

func (f *Feed) Row(
	ctx context.Context,
	threadID string,
	seq int64,
) (
	ledger.Row,
	error,
) {
	return f.reading.Row(ctx, threadID, seq)
}

func (f *Feed) Blob(
	ctx context.Context,
	threadID string,
	ref string,
) (
	[]byte,
	error,
) {
	return f.reading.Blob(ctx, threadID, ref)
}
