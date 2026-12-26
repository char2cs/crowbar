package selection_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/selection"
)

type leavingCase struct {
	name    string
	staged  []string
	skipped []string
	want    []string
}

func (tc leavingCase) run(t *testing.T) {
	_, leaving, err := selection.Split(scriptedGit{staged: staged(tc.staged...)}, "/r", nil, tc.skipped)
	if err != nil {
		t.Fatalf("split: %v", err)
	}
	if !slices.Equal(leaving, tc.want) {
		t.Fatalf("leaving %q, want %q", leaving, tc.want)
	}
}

func TestAStagedChangeLeavesEveryNameItTouches(t *testing.T) {
	cases := []leavingCase{
		{name: "an edit", staged: []string{"M", "a"}, skipped: []string{"a"}, want: []string{spec("a")}},
		{name: "a deletion", staged: []string{"D", "a"}, skipped: []string{"a"}, want: []string{spec("a")}},
		{
			name:    "a rename listed as two files",
			staged:  []string{"R090", "a", "b"},
			skipped: []string{"a"},
			want:    []string{spec("a")},
		},
		{
			name:    "a rename listed as one file",
			staged:  []string{"R090", "a", "b"},
			skipped: []string{"b"},
			want:    []string{spec("b"), spec("a")},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
