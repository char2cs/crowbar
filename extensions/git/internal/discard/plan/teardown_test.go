package plan_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard/plan"
)

func TestHasCheck(t *testing.T) {
	tests := []struct {
		name string
		in   []plan.Teardown
		want bool
	}{
		{name: "none", want: false},
		{name: "plain teardowns", in: []plan.Teardown{{Forced: true}}, want: false},
		{name: "owned", in: []plan.Teardown{{}, {Owned: "k"}}, want: true},
		{name: "drop", in: []plan.Teardown{{Drop: "k"}}, want: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := plan.HasCheck(tc.in); got != tc.want {
				t.Fatalf("HasCheck = %v, want %v", got, tc.want)
			}
		})
	}
}
