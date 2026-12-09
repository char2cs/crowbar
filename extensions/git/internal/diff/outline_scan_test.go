package diff_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/diff"
)

const maxHunks = 1000

func outlineOf(
	t *testing.T,
	text string,
) []diff.FileOutline {
	t.Helper()
	git := diff.NewFixedGit(cli.Result{Stdout: text})
	files, err := diff.New(git).RangeOutline("/repo", "base..HEAD")
	if err != nil {
		t.Fatalf("outline: %v", err)
	}
	return files
}

func manyHunks(count int) string {
	var text strings.Builder
	text.WriteString("diff --git a/big.txt b/big.txt\n--- a/big.txt\n+++ b/big.txt\n")
	for i := 1; i <= count; i++ {
		fmt.Fprintf(&text, "@@ -%d +%d @@\n-x\n+y\n", i*2, i*2)
	}
	return text.String()
}

type outlineScanCase struct {
	name string
	text string
	want []diff.FileOutline
}

func (tc outlineScanCase) run(t *testing.T) {
	if got := outlineOf(t, tc.text); !reflect.DeepEqual(got, tc.want) {
		t.Fatalf("outline = %+v, want %+v", got, tc.want)
	}
}

func TestOutlineScansTheDiffText(t *testing.T) {
	cases := []outlineScanCase{
		{
			name: "empty diff",
			text: "",
			want: []diff.FileOutline{},
		},
		{
			name: "deleted file keeps the path of the diff header",
			text: "diff --git a/gone.txt b/gone.txt\ndeleted file mode 100644\n--- a/gone.txt\n+++ /dev/null\n@@ -1,2 +0,0 @@\n-a\n-b\n",
			want: []diff.FileOutline{{Path: "gone.txt", Hunks: []diff.HunkShape{{OldStart: 1, OldLines: 2}}}},
		},
		{
			name: "binary file",
			text: "diff --git a/img.png b/img.png\nBinary files a/img.png and b/img.png differ\n",
			want: []diff.FileOutline{{Path: "img.png", Hunks: []diff.HunkShape{}, IsBinary: true}},
		},
		{
			name: "rename carries both paths",
			text: "diff --git a/old.txt b/new.txt\nsimilarity index 90%\nrename from old.txt\nrename to new.txt\n@@ -1 +1 @@\n-a\n+b\n",
			want: []diff.FileOutline{{Path: "new.txt", OldPath: "old.txt", Hunks: []diff.HunkShape{{OldStart: 1, OldLines: 1, NewStart: 1, NewLines: 1}}}},
		},
		{
			name: "body lines that look like headers do not start a file",
			text: "diff --git a/a.txt b/a.txt\n@@ -1,2 +1,2 @@\n-diff --git a/fake b/fake\n+diff --git a/fake b/fake\n",
			want: []diff.FileOutline{{Path: "a.txt", Hunks: []diff.HunkShape{{OldStart: 1, OldLines: 2, NewStart: 1, NewLines: 2}}}},
		},
		{
			name: "no newline marker does not consume the hunk",
			text: "diff --git a/a.txt b/a.txt\n@@ -1 +1 @@\n-a\n\\ No newline at end of file\n+b\n\\ No newline at end of file\ndiff --git a/b.txt b/b.txt\n",
			want: []diff.FileOutline{
				{Path: "a.txt", Hunks: []diff.HunkShape{{OldStart: 1, OldLines: 1, NewStart: 1, NewLines: 1}}},
				{Path: "b.txt", Hunks: []diff.HunkShape{}},
			},
		},
		{
			name: "a short hunk ends at the next header",
			text: "diff --git a/a.txt b/a.txt\n@@ -1,5 +1,5 @@\n a\ndiff --git a/b.txt b/b.txt\n",
			want: []diff.FileOutline{
				{Path: "a.txt", Hunks: []diff.HunkShape{{OldStart: 1, OldLines: 5, NewStart: 1, NewLines: 5}}},
				{Path: "b.txt", Hunks: []diff.HunkShape{}},
			},
		},
		{
			name: "empty line inside a hunk counts as context",
			text: "diff --git a/a.txt b/a.txt\n@@ -1,2 +1,2 @@\n\n a\ndiff --git a/b.txt b/b.txt\n",
			want: []diff.FileOutline{
				{Path: "a.txt", Hunks: []diff.HunkShape{{OldStart: 1, OldLines: 2, NewStart: 1, NewLines: 2}}},
				{Path: "b.txt", Hunks: []diff.HunkShape{}},
			},
		},
		{
			name: "lines before the first file are ignored",
			text: "warning: something\n@@ -1 +1 @@\ndiff --git a/a.txt b/a.txt\n",
			want: []diff.FileOutline{{Path: "a.txt", Hunks: []diff.HunkShape{}}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type hunkCapCase struct {
	name        string
	hunks       int
	wantHunks   int
	wantPartial bool
}

func (tc hunkCapCase) run(t *testing.T) {
	files := outlineOf(t, manyHunks(tc.hunks))
	if len(files) != 1 {
		t.Fatalf("outline has %d files, want 1", len(files))
	}
	if len(files[0].Hunks) != tc.wantHunks {
		t.Fatalf("hunks = %d, want %d", len(files[0].Hunks), tc.wantHunks)
	}
	if files[0].IsPartial != tc.wantPartial {
		t.Fatalf("partial = %v, want %v", files[0].IsPartial, tc.wantPartial)
	}
}

func TestOutlineCapsTheHunksOfAFile(t *testing.T) {
	cases := []hunkCapCase{
		{name: "at the cap", hunks: maxHunks, wantHunks: maxHunks},
		{name: "past the cap", hunks: maxHunks + 5, wantHunks: maxHunks, wantPartial: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
