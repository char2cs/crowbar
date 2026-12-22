package sink

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync/atomic"

	"github.com/char2cs/crowbar/api/internal/domain/document"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/filechange"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/model"
)

type Dispatcher struct {
	emitter  Emitter
	revision atomic.Uint64
}

func New(
	emitter Emitter,
) *Dispatcher {
	return &Dispatcher{emitter: emitter}
}

func (d *Dispatcher) OnFileChange(
	ctx context.Context,
	evt filechange.Event,
) {
	d.OnTreeChange(ctx, model.ReportChanges, evt)
}

func (d *Dispatcher) OnTreeChange(
	ctx context.Context,
	report model.Report,
	evt filechange.Event,
) {
	signal := event.Signal{Name: event.FsChanged, Target: targetOf(evt)}
	if report == model.ReportStale {
		signal.Revision = d.revision.Add(1)
		d.emitter.Signal(signal)
		return
	}
	payload, err := json.Marshal(evt)
	if err != nil {
		slog.ErrorContext(ctx, "file sink: encode change", "path", evt.Path, "err", err)
		return
	}
	signal.Revision = d.revision.Add(1)
	signal.Payload = payload
	d.emitter.Signal(signal)
}

func targetOf(
	evt filechange.Event,
) string {
	if evt.Authority == document.AuthorityHost {
		return evt.Path
	}
	return evt.WsID
}
