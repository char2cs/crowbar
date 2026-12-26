package tree_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/summary"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/tree"
)

type parseNumstatCase struct {
	name string
	text string
	want map[string]summary.Count
}

func (tc parseNumstatCase) run(t *testing.T) {
	got := tree.ParseNumstat(tc.text)
	if len(got) != len(tc.want) {
		t.Fatalf("ParseNumstat = %v, want %v", got, tc.want)
	}
	for path, count := range tc.want {
		if got[path] != count {
			t.Fatalf("%q = %+v, want %+v", path, got[path], count)
		}
	}
}

func TestParseNumstat(t *testing.T) {
	tests := []parseNumstatCase{
		{name: "empty", text: "", want: map[string]summary.Count{}},
		{name: "plain", text: "3\t1\ta.go\x002\t0\tb.go\x00", want: map[string]summary.Count{"a.go": {Additions: 3, Deletions: 1}, "b.go": {Additions: 2}}},
		{name: "binary", text: "-\t-\ti.png\x00", want: map[string]summary.Count{"i.png": {Additions: -1, Deletions: -1}}},
		{name: "rename keeps the new path", text: "1\t1\t\x00old\x00new\x00", want: map[string]summary.Count{"new": {Additions: 1, Deletions: 1}}},
		{name: "rename cut short", text: "1\t1\t\x00old", want: map[string]summary.Count{}},
		{name: "unreadable counts", text: "x\ty\tf\x00", want: map[string]summary.Count{"f": {}}},
		{name: "short record", text: "oops\x00", want: map[string]summary.Count{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
