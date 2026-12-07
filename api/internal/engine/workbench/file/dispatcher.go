package file

import (
	"context"
	"sync/atomic"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type dispatcher struct {
	emitter  Emitter
	revision atomic.Uint64
}

func (d *dispatcher) OnFileChange(
	_ context.Context,
	evt domain.FileChangeEvent,
) {
	d.emitter.Signal(event.Signal{
		Name:     event.FsChanged,
		Target:   targetOf(evt),
		Revision: d.revision.Add(1),
	})
}

func targetOf(
	evt domain.FileChangeEvent,
) string {
	if evt.Authority == domain.DocumentAuthorityHost {
		return evt.Path
	}
	return evt.WsID
}
