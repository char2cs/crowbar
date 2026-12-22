package diagnostic_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/diagnostic"
)

func TestPublisher_Publish(t *testing.T) {
	tests := []struct {
		name   string
		events []domlsp.DiagnosticsEvent
		want   []event.Signal
	}{
		{name: "no events emit nothing"},
		{
			name:   "an event signals its target",
			events: []domlsp.DiagnosticsEvent{{WsID: Cwd}},
			want:   []event.Signal{{Name: event.Name(wire.SignalDiagnostics), Target: Cwd, Revision: 1}},
		},
		{
			name:   "revisions keep rising across targets",
			events: []domlsp.DiagnosticsEvent{{WsID: Cwd}, {WsID: OtherCwd}, {WsID: Cwd}},
			want: []event.Signal{
				{Name: event.Name(wire.SignalDiagnostics), Target: Cwd, Revision: 1},
				{Name: event.Name(wire.SignalDiagnostics), Target: OtherCwd, Revision: 2},
				{Name: event.Name(wire.SignalDiagnostics), Target: Cwd, Revision: 3},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			emitter := &Emitter{}
			p := diagnostic.NewPublisher(emitter)

			publishAll(p, tt.events)

			assert.Equal(t, tt.want, emitter.Emitted())
		})
	}
}

func publishAll(
	p *diagnostic.Publisher,
	events []domlsp.DiagnosticsEvent,
) {
	for _, diagnostics := range events {
		p.Publish(diagnostics)
	}
}
