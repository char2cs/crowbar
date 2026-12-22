package feed

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/frame"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/snapshot"
	modeltelemetry "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/telemetry"
)

type Feed interface {
	Snapshot(
		ctx context.Context,
		threadID string,
	) (
		snapshot.Thread,
		error,
	)
	Subscribe(
		ctx context.Context,
		threadID string,
		since int64,
		windowBytes int64,
	) (
		<-chan frame.Frame,
		error,
	)
	Telemetry(
		threadID string,
	) (
		modeltelemetry.Telemetry,
		bool,
	)
	Handoff(
		ctx context.Context,
		threadID string,
	) (
		string,
		error,
	)
	Rows(
		ctx context.Context,
		threadID string,
		before int64,
		bytes int64,
	) (
		frame.RowsPage,
		error,
	)
	Row(
		ctx context.Context,
		threadID string,
		seq int64,
	) (
		ledger.Row,
		error,
	)
	Blob(
		ctx context.Context,
		threadID string,
		ref string,
	) (
		[]byte,
		error,
	)
	TelemetryOnSurface(
		ctx context.Context,
		threadID string,
	) bool
}

func New(
	deps Deps,
) Feed {
	return feeding{
		threads:   deps.Threads,
		streaming: deps.Streaming,
		reading:   deps.Reading,
		telemetry: deps.Telemetry,
		handoff:   deps.Handoff,
		surface:   deps.Surface,
	}
}
