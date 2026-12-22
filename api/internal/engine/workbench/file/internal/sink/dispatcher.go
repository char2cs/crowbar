package sink

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync/atomic"

	"github.com/char2cs/crowbar/api/internal/domain/document"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/filechange"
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
	payload, err := json.Marshal(evt)
	if err != nil {
		slog.ErrorContext(ctx, "file sink: encode change", "path", evt.Path, "err", err)
		return
	}
	d.emitter.Signal(event.Signal{
		Name:     event.FsChanged,
		Target:   targetOf(evt),
		Revision: d.revision.Add(1),
		Payload:  payload,
	})
}

func targetOf(
	evt filechange.Event,
) string {
	if evt.Authority == document.AuthorityHost {
		return evt.Path
	}
	return evt.WsID
}
