package spec_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func TestEventSpec_WireEvent(t *testing.T) {
	testCases := []struct {
		name          string
		event         spec.EventSpec
		wantWire      spec.WireRef
		wantDirection string
	}{
		{"inbound", spec.EventSpec{In: spec.WireRef{"a"}}, spec.WireRef{"a"}, "in"},
		{"outbound", spec.EventSpec{Out: spec.WireRef{"b"}}, spec.WireRef{"b"}, "out"},
		{"ask", spec.EventSpec{Ask: spec.WireRef{"c"}}, spec.WireRef{"c"}, "ask"},
		{"in beats out and ask", spec.EventSpec{In: spec.WireRef{"a"}, Out: spec.WireRef{"b"}, Ask: spec.WireRef{"c"}}, spec.WireRef{"a"}, "in"},
		{"out beats ask", spec.EventSpec{Out: spec.WireRef{"b"}, Ask: spec.WireRef{"c"}}, spec.WireRef{"b"}, "out"},
		{"nothing declared", spec.EventSpec{}, nil, ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			wire, direction := testCase.event.WireEvent()

			assert.Equal(t, testCase.wantWire, wire)
			assert.Equal(t, testCase.wantDirection, direction)
		})
	}
}
