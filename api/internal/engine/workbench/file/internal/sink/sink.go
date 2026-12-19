package sink

import (
	"context"
	"sync/atomic"

	"github.com/char2cs/crowbar/api/internal/domain/document"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/filechange"
)

type Emitter interface {
	Signal(
		sig event.Signal,
	)
}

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
	_ context.Context,
	evt filechange.Event,
) {
	d.emitter.Signal(event.Signal{
		Name:     event.FsChanged,
		Target:   targetOf(evt),
		Revision: d.revision.Add(1),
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
