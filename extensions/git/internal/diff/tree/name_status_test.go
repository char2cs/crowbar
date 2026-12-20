package tree_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/summary"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/tree"
)

type parseNameStatusCase struct {
	name string
	text string
	want []summary.Summary
}

func (tc parseNameStatusCase) run(t *testing.T) {
	if got := tree.ParseNameStatus(tc.text); !slices.Equal(got, tc.want) {
		t.Fatalf("ParseNameStatus = %+v, want %+v", got, tc.want)
	}
}

func TestParseNameStatus(t *testing.T) {
	tests := []parseNameStatusCase{
		{name: "empty", text: "", want: []summary.Summary{}},
		{name: "plain codes", text: "A\x00a\x00M\x00b\x00D\x00c\x00", want: []summary.Summary{
			{Path: "a", Status: summary.StatusAdded},
			{Path: "b", Status: summary.StatusModified},
			{Path: "c", Status: summary.StatusDeleted},
		}},
		{name: "rename and copy", text: "R100\x00old\x00new\x00C75\x00src\x00dst\x00", want: []summary.Summary{
			{OldPath: "old", Path: "new", Status: summary.StatusRenamed},
			{OldPath: "src", Path: "dst", Status: summary.StatusRenamed},
		}},
		{name: "code without a path", text: "A", want: []summary.Summary{{Status: summary.StatusAdded}}},
		{name: "unknown code reads as modified", text: "T\x00t\x00", want: []summary.Summary{{Path: "t", Status: summary.StatusModified}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
