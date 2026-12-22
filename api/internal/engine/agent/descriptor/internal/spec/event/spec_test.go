package event_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/event"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/wire"
)

func TestEventSpec_WireEvent(t *testing.T) {
	testCases := []struct {
		name          string
		event         event.Spec
		wantWire      wire.Ref
		wantDirection string
	}{
		{"inbound", event.Spec{In: wire.Ref{"a"}}, wire.Ref{"a"}, "in"},
		{"outbound", event.Spec{Out: wire.Ref{"b"}}, wire.Ref{"b"}, "out"},
		{"ask", event.Spec{Ask: wire.Ref{"c"}}, wire.Ref{"c"}, "ask"},
		{"in beats out and ask", event.Spec{In: wire.Ref{"a"}, Out: wire.Ref{"b"}, Ask: wire.Ref{"c"}}, wire.Ref{"a"}, "in"},
		{"out beats ask", event.Spec{Out: wire.Ref{"b"}, Ask: wire.Ref{"c"}}, wire.Ref{"b"}, "out"},
		{"nothing declared", event.Spec{}, nil, ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			wired, direction := testCase.event.WireEvent()

			assert.Equal(t, testCase.wantWire, wired)
			assert.Equal(t, testCase.wantDirection, direction)
		})
	}
}
