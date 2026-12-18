package answer_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/answer"
)

func TestAnswerCapability_Accepts(t *testing.T) {
	capability := answer.Capability{Keys: []string{"yes", "no"}}
	cases := []struct {
		name string
		key  string
		want bool
	}{
		{name: "a declared key", key: "yes", want: true},
		{name: "another declared key", key: "no", want: true},
		{name: "an undeclared key", key: "maybe", want: false},
		{name: "an empty key", key: "", want: false},
	}
	for _, tc := range cases {
		if got := capability.Accepts(tc.key); got != tc.want {
			t.Fatalf("%s: Accepts(%q) = %v, want %v", tc.name, tc.key, got, tc.want)
		}
	}
}
