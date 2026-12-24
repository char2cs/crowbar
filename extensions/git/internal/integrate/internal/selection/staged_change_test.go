package selection_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/selection"
)

type leavingCase struct {
	name   string
	staged []string
	want   []string
}

func (tc leavingCase) run(t *testing.T) {
	_, leaving, err := selection.Split(scriptedGit{staged: staged(tc.staged...)}, "/r", nil)
	if err != nil {
		t.Fatalf("split: %v", err)
	}
	if !slices.Equal(leaving, tc.want) {
		t.Fatalf("leaving %q, want %q", leaving, tc.want)
	}
}

func TestAStagedChangeLeavesEveryNameItTouches(t *testing.T) {
	cases := []leavingCase{
		{name: "an edit", staged: []string{"M", "a"}, want: []string{"a"}},
		{name: "a deletion", staged: []string{"D", "a"}, want: []string{"a"}},
		{name: "a rename", staged: []string{"R090", "a", "b"}, want: []string{"b", "a"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
