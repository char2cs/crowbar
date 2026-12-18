package outboundmap_test

import (
	"encoding/json"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/outboundmap"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func outboundDescriptor() *descriptor.Descriptor {
	return &descriptor.Descriptor{
		ID: "acme",
		Events: map[string]descriptor.EventSpec{
			"compact_start": {Out: descriptor.WireRef{"prompt"}, Send: map[string]any{"text": "/compact"}},
			"interrupt":     {Out: descriptor.WireRef{"turn/interrupt"}, Send: map[string]any{"threadId": "{session_id}"}},
			"prompt": {
				Out:  descriptor.WireRef{"turn/start"},
				Send: map[string]any{"threadId": "{session_id}", "input": "{text}"},
			},
			"typed": {Out: descriptor.WireRef{"cancel"}, Send: map[string]any{"retries": 3}},
			"session_start": {
				In:  descriptor.WireRef{"SessionStart"},
				Map: descriptor.FieldMap{"session_id": descriptor.Paths("session_id")},
			},
		},
	}
}

func TestOutbound_Call(t *testing.T) {
	tests := []struct {
		name     string
		event    string
		values   map[string]string
		wantWire string
		wantSend map[string]string
		wantOK   bool
	}{
		{
			name:     "fills the declared payload",
			event:    "interrupt",
			values:   map[string]string{"session_id": "s-1"},
			wantWire: "turn/interrupt",
			wantSend: map[string]string{"threadId": "s-1"},
			wantOK:   true,
		},
		{
			name:     "substitutes every placeholder",
			event:    "prompt",
			values:   map[string]string{"session_id": "s-9", "text": "hello"},
			wantWire: "turn/start",
			wantSend: map[string]string{"threadId": "s-9", "input": "hello"},
			wantOK:   true,
		},
		{
			name:     "passes a literal through unchanged",
			event:    "compact_start",
			wantWire: "prompt",
			wantSend: map[string]string{"text": "/compact"},
			wantOK:   true,
		},
		{
			name:     "turns an unsupplied placeholder into empty text",
			event:    "interrupt",
			wantWire: "turn/interrupt",
			wantSend: map[string]string{"threadId": ""},
			wantOK:   true,
		},
		{
			name:     "renders a typed literal as text",
			event:    "typed",
			wantWire: "cancel",
			wantSend: map[string]string{"retries": "3"},
			wantOK:   true,
		},
		{name: "refuses an undeclared event", event: "never_declared"},
		{name: "refuses an inbound event", event: "session_start"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			wire, send, ok := outboundmap.NewOutbound(outboundDescriptor()).Call(test.event, test.values)

			assert.Equal(t, test.wantOK, ok)
			assert.Equal(t, test.wantWire, wire)
			assert.Equal(t, test.wantSend, send)
		})
	}
}

func TestOutbound_TypedKeepsTheCapturedJSONTypeOfAnExactPlaceholder(t *testing.T) {
	d := &descriptor.Descriptor{ID: "acme", Events: map[string]descriptor.EventSpec{
		"interrupt": {Out: descriptor.WireRef{"cancel"}, Send: map[string]any{
			"generation": "{gen}", "flag": "{on}", "id": "{session_id}",
			"label": "g{gen}", "retries": 3, "fenced": true,
		}},
	}}
	values := map[string]string{"gen": "7", "on": "true", "session_id": "12345"}

	wire, send, ok := outboundmap.NewOutbound(d).Typed("interrupt", values, outboundmap.OutboundLiterals{"gen": {}, "on": {}})

	require.True(t, ok)
	assert.Equal(t, "cancel", wire)
	got, err := json.Marshal(send)
	require.NoError(t, err)
	assert.JSONEq(t, `{"fenced":true,"flag":true,"generation":7,"id":"12345","label":"g7","retries":3}`, string(got))
}

func TestOutbound_TypedAnEventWithoutASendBlockHasAnEmptyPayload(t *testing.T) {
	d := &descriptor.Descriptor{ID: "acme", Events: map[string]descriptor.EventSpec{
		"stop": {Out: descriptor.WireRef{"halt"}},
	}}

	wire, send, ok := outboundmap.NewOutbound(d).Typed("stop", nil, nil)

	require.True(t, ok)
	assert.Equal(t, "halt", wire)
	assert.Equal(t, map[string]any{}, send)
}
