package scan_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
)

type outlineCase struct {
	name string
	text string
	want []scan.FileOutline
}

func (tc outlineCase) run(t *testing.T) {
	got := scan.OutlineOf(t, tc.text)
	if len(got) != len(tc.want) {
		t.Fatalf("Outline = %+v, want %+v", got, tc.want)
	}
	for i := range got {
		if !sameOutline(got[i], tc.want[i]) {
			t.Fatalf("file %d = %+v, want %+v", i, got[i], tc.want[i])
		}
	}
}

func TestOutline(t *testing.T) {
	tests := []outlineCase{
		{name: "empty", text: "", want: []scan.FileOutline{}},
		{
			name: "hunks and a body that looks like a header",
			text: "diff --git a/f b/f\n--- a/f\n+++ b/f\n@@ -1,2 +1,3 @@\n a\n+diff --git a/x b/x\n+b\n b\n",
			want: []scan.FileOutline{{Path: "f", Hunks: []scan.HunkShape{{OldStart: 1, OldLines: 2, NewStart: 1, NewLines: 3}}}},
		},
		{
			name: "rename",
			text: "diff --git a/old b/new\nsimilarity index 90%\nrename from old\nrename to new\n",
			want: []scan.FileOutline{{Path: "new", OldPath: "old", Hunks: []scan.HunkShape{}}},
		},
		{
			name: "mode change alone",
			text: "diff --git a/run.sh b/run.sh\nold mode 100644\nnew mode 100755\n",
			want: []scan.FileOutline{{Path: "run.sh", OldMode: "100644", NewMode: "100755", Hunks: []scan.HunkShape{}}},
		},
		{
			name: "binary",
			text: "diff --git a/i.png b/i.png\nBinary files a/i.png and b/i.png differ\n",
			want: []scan.FileOutline{{Path: "i.png", IsBinary: true, Hunks: []scan.HunkShape{}}},
		},
		{
			name: "deleted file keeps the header path",
			text: "diff --git a/g b/g\n--- a/g\n+++ /dev/null\n@@ -1 +0,0 @@\n-x\n",
			want: []scan.FileOutline{{Path: "g", Hunks: []scan.HunkShape{{OldStart: 1, OldLines: 1, NewStart: 0, NewLines: 0}}}},
		},
		{
			name: "two files",
			text: "diff --git a/a b/a\ndiff --git a/b b/b\n",
			want: []scan.FileOutline{{Path: "a", Hunks: []scan.HunkShape{}}, {Path: "b", Hunks: []scan.HunkShape{}}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func sameOutline(
	a scan.FileOutline,
	b scan.FileOutline,
) bool {
	failed := a.Path != b.Path || a.OldPath != b.OldPath || a.IsBinary != b.IsBinary || a.OldMode != b.OldMode || a.NewMode != b.NewMode || a.IsPartial != b.IsPartial || len(a.Hunks) != len(b.Hunks)
	if failed {
		return false
	}
	for i := range a.Hunks {
		if a.Hunks[i] != b.Hunks[i] {
			return false
		}
	}
	return true
}

func TestOutlineCapsRecordedHunks(t *testing.T) {
	var text strings.Builder
	text.WriteString("diff --git a/f b/f\n")
	const hunks = 1001
	for range hunks {
		text.WriteString("@@ -1 +1 @@\n-a\n+b\n")
	}
	got := scan.OutlineOf(t, text.String())
	failed := len(got) != 1 || !got[0].IsPartial || len(got[0].Hunks) != 1000
	if failed {
		t.Fatalf("hunks = %d partial = %v", len(got[0].Hunks), got[0].IsPartial)
	}
}
