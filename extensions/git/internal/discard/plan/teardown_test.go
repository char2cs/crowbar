package plan_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard/plan"
)

type hasCheckCase struct {
	name string
	in   []plan.Teardown
	want bool
}

func (tc hasCheckCase) run(t *testing.T) {
	if got := plan.HasCheck(tc.in); got != tc.want {
		t.Fatalf("HasCheck = %v, want %v", got, tc.want)
	}
}

func TestHasCheck(t *testing.T) {
	tests := []hasCheckCase{
		{name: "none", want: false},
		{name: "plain teardowns", in: []plan.Teardown{{Reattach: "main"}}, want: false},
		{name: "owned", in: []plan.Teardown{{}, {Owned: "k"}}, want: true},
		{name: "drop", in: []plan.Teardown{{Drop: "k"}}, want: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
