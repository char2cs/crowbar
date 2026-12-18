package lsp

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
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
			events: []domlsp.DiagnosticsEvent{{WsID: cwd}},
			want:   []event.Signal{{Name: diagnosticsSignal, Target: cwd, Revision: 1}},
		},
		{
			name:   "revisions keep rising across targets",
			events: []domlsp.DiagnosticsEvent{{WsID: cwd}, {WsID: otherCwd}, {WsID: cwd}},
			want: []event.Signal{
				{Name: diagnosticsSignal, Target: cwd, Revision: 1},
				{Name: diagnosticsSignal, Target: otherCwd, Revision: 2},
				{Name: diagnosticsSignal, Target: cwd, Revision: 3},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			emitter := &fakeEmitter{}
			p := &publisher{emitter: emitter}

			publishAll(p, tt.events)

			assert.Equal(t, tt.want, emitter.emitted())
		})
	}
}

func publishAll(
	p *publisher,
	events []domlsp.DiagnosticsEvent,
) {
	for _, diagnostics := range events {
		p.publish(diagnostics)
	}
}
