package diagnostic

import (
	"sync/atomic"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
)

const signalName = event.Name(wire.SignalDiagnostics)

type Emitter interface {
	Signal(
		sig event.Signal,
	)
}

type Publisher struct {
	emitter  Emitter
	revision atomic.Uint64
}

func NewPublisher(
	emitter Emitter,
) *Publisher {
	return &Publisher{emitter: emitter}
}

func (p *Publisher) Publish(
	diagnosticsEvent domlsp.DiagnosticsEvent,
) {
	p.emitter.Signal(event.Signal{
		Name:     signalName,
		Target:   diagnosticsEvent.WsID,
		Revision: p.revision.Add(1),
	})
}
