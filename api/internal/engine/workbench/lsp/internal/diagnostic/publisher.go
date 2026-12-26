package diagnostic

import (
	"sync/atomic"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
)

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
		Name:     event.Diagnostics,
		Target:   diagnosticsEvent.WsID,
		Revision: p.revision.Add(1),
	})
}
