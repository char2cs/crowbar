package model_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func TestCapabilities_Declares(t *testing.T) {
	capabilities := model.Capabilities{Observes: []string{"tool_use", "message"}}
	cases := []struct {
		name string
		kind string
		want bool
	}{
		{name: "an observed kind", kind: "tool_use", want: true},
		{name: "another observed kind", kind: "message", want: true},
		{name: "an unobserved kind", kind: "plan", want: false},
	}
	for _, tc := range cases {
		if got := capabilities.Declares(tc.kind); got != tc.want {
			t.Fatalf("%s: Declares(%q) = %v, want %v", tc.name, tc.kind, got, tc.want)
		}
	}
}
