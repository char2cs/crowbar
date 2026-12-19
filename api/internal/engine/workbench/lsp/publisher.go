package lsp

import (
	"sync/atomic"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
)

const diagnosticsSignal = event.Name(wire.SignalDiagnostics)

type publisher struct {
	emitter  Emitter
	revision atomic.Uint64
}

func (p *publisher) publish(
	diagnosticsEvent domlsp.DiagnosticsEvent,
) {
	p.emitter.Signal(event.Signal{
		Name:     diagnosticsSignal,
		Target:   diagnosticsEvent.WsID,
		Revision: p.revision.Add(1),
	})
}
