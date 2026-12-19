package file

import (
	"context"
	"sync/atomic"

	"github.com/char2cs/crowbar/api/internal/domain/document"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/filechange"
)

type dispatcher struct {
	emitter  Emitter
	revision atomic.Uint64
}

func (d *dispatcher) OnFileChange(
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
