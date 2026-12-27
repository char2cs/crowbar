package scan_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
)

type outlineReadsThePathFromTheDiffHeaderCase struct {
	name   string
	header string
	want   string
}

func (tc outlineReadsThePathFromTheDiffHeaderCase) run(t *testing.T) {
	got := scan.OutlineOf(t, tc.header+"\n")
	if len(got) != 1 || got[0].Path != tc.want {
		t.Fatalf("Outline = %+v, want path %q", got, tc.want)
	}
}

func TestOutlineReadsThePathFromTheDiffHeader(t *testing.T) {
	tests := []outlineReadsThePathFromTheDiffHeaderCase{
		{name: "plain", header: "diff --git a/dir/f.go b/dir/f.go", want: "dir/f.go"},
		{name: "quoted", header: `diff --git "a/sp ace.go" "b/sp ace.go"`, want: "sp ace.go"},
		{name: "quoted with escapes", header: `diff --git "a/t\303\251.go" "b/t\303\251.go"`, want: "té.go"},
		{name: "no side directory", header: "diff --git file", want: "file"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
