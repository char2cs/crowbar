package feed

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/capability"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/frame"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/snapshot"
	modeltelemetry "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/telemetry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/feed/access"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/handoff"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/store"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/telemetry"
)

type feeding struct {
	threads   store.Threads
	streaming access.Streaming
	reading   access.Reading
	telemetry telemetry.Telemetry
	handoff   handoff.Handoff
	surface   capability.Telemetry
}

func (f feeding) Snapshot(
	ctx context.Context,
	threadID string,
) (
	snapshot.Thread,
	error,
) {
	return f.threads.Get(ctx, threadID)
}

func (f feeding) Subscribe(
	ctx context.Context,
	threadID string,
	since int64,
	windowBytes int64,
) (
	<-chan frame.Frame,
	error,
) {
	return f.streaming.Subscribe(ctx, threadID, since, windowBytes)
}

func (f feeding) Telemetry(
	threadID string,
) (
	modeltelemetry.Telemetry,
	bool,
) {
	return f.telemetry.Get(threadID)
}

func (f feeding) Handoff(
	ctx context.Context,
	threadID string,
) (
	string,
	error,
) {
	return f.handoff.AssembleHandoff(ctx, threadID)
}

func (f feeding) Rows(
	ctx context.Context,
	threadID string,
	before int64,
	bytes int64,
) (
	frame.RowsPage,
	error,
) {
	return f.reading.Rows(ctx, threadID, before, bytes)
}

func (f feeding) Row(
	ctx context.Context,
	threadID string,
	seq int64,
) (
	ledger.Row,
	error,
) {
	return f.reading.Row(ctx, threadID, seq)
}

func (f feeding) Blob(
	ctx context.Context,
	threadID string,
	ref string,
) (
	[]byte,
	error,
) {
	return f.reading.Blob(ctx, threadID, ref)
}

func (f feeding) TelemetryOnSurface(
	ctx context.Context,
	threadID string,
) bool {
	return f.surface.TelemetryOnChatSurface(ctx, threadID)
}
