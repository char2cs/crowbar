package scan_test

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/part"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
)

const maxHunks = 1000

type filesCase struct {
	name string
	text string
	want []scan.ChangedFile
}

func (tc filesCase) run(t *testing.T) {
	if got := scan.FilesOf(t, tc.text); !reflect.DeepEqual(got, tc.want) {
		t.Fatalf("files = %+v, want %+v", got, tc.want)
	}
}

func hunks(shapes ...scan.HunkShape) []scan.HunkShape {
	return append([]scan.HunkShape{}, shapes...)
}

func TestAFileCarriesItsStatusItsCountsAndItsHunks(t *testing.T) {
	cases := []filesCase{
		{name: "nothing changed", want: []scan.ChangedFile{}},
		{
			name: "changed, with a body that looks like a header",
			text: "diff --git a/f b/f\nindex 1..2 100644\n--- a/f\n+++ b/f\n@@ -1,3 +1,4 @@\n a\n+diff --git a/x b/x\n+b\n-c\n b\n",
			want: []scan.ChangedFile{{
				Path: "f", Status: scan.StatusModified, Additions: 2, Deletions: 1,
				Hunks: hunks(scan.HunkShape{OldStart: 1, OldLines: 3, NewStart: 1, NewLines: 4}),
			}},
		},
		{
			name: "added",
			text: "diff --git a/n b/n\nnew file mode 100644\nindex 0..1\n--- /dev/null\n+++ b/n\n@@ -0,0 +1,2 @@\n+a\n+b\n",
			want: []scan.ChangedFile{{
				Path: "n", Status: scan.StatusAdded, Additions: 2, Hunks: hunks(scan.HunkShape{NewStart: 1, NewLines: 2}),
			}},
		},
		{
			name: "added empty, then another",
			text: "diff --git a/n b/n\nnew file mode 100644\nindex 0..1\ndiff --git a/m b/m\nnew file mode 100644\n",
			want: []scan.ChangedFile{
				{Path: "n", Status: scan.StatusAdded, Hunks: hunks()},
				{Path: "m", Status: scan.StatusAdded, Hunks: hunks()},
			},
		},
		{
			name: "deleted",
			text: "diff --git a/g b/g\ndeleted file mode 100644\n--- a/g\n+++ /dev/null\n@@ -1 +0,0 @@\n-x\n",
			want: []scan.ChangedFile{{
				Path: "g", Status: scan.StatusDeleted, Deletions: 1, Hunks: hunks(scan.HunkShape{OldStart: 1, OldLines: 1}),
			}},
		},
		{
			name: "renamed",
			text: "diff --git a/old b/new\nsimilarity index 100%\nrename from old\nrename to new\n",
			want: []scan.ChangedFile{{Path: "new", OldPath: "old", Status: scan.StatusRenamed, Hunks: hunks()}},
		},
		{
			name: "copied",
			text: "diff --git a/old b/new\nsimilarity index 100%\ncopy from old\ncopy to new\n",
			want: []scan.ChangedFile{{Path: "new", OldPath: "old", Status: scan.StatusRenamed, Hunks: hunks()}},
		},
		{
			name: "another mode",
			text: "diff --git a/run.sh b/run.sh\nold mode 100644\nnew mode 100755\n",
			want: []scan.ChangedFile{{
				Path: "run.sh", Status: scan.StatusModified, OldMode: "100644", NewMode: "100755", Hunks: hunks(),
			}},
		},
		{
			name: "binary",
			text: "diff --git a/i.png b/i.png\nBinary files a/i.png and b/i.png differ\n",
			want: []scan.ChangedFile{{
				Path: "i.png", Status: scan.StatusModified, Additions: -1, Deletions: -1, IsBinary: true, Hunks: hunks(),
			}},
		},
		{
			name: "without a last line feed",
			text: "diff --git a/a b/a\n@@ -1 +1 @@\n-a\n\\ No newline at end of file\n+b\n\\ No newline at end of file\ndiff --git a/b b/b\n",
			want: []scan.ChangedFile{
				{
					Path: "a", Status: scan.StatusModified, Additions: 1, Deletions: 1,
					Hunks: hunks(scan.HunkShape{OldStart: 1, OldLines: 1, NewStart: 1, NewLines: 1}),
				},
				{Path: "b", Status: scan.StatusModified, Hunks: hunks()},
			},
		},
		{
			name: "an empty line inside a hunk is context",
			text: "diff --git a/a b/a\n@@ -1,2 +1,2 @@\n\n a\ndiff --git a/b b/b\n",
			want: []scan.ChangedFile{
				{
					Path: "a", Status: scan.StatusModified,
					Hunks: hunks(scan.HunkShape{OldStart: 1, OldLines: 2, NewStart: 1, NewLines: 2}),
				},
				{Path: "b", Status: scan.StatusModified, Hunks: hunks()},
			},
		},
		{
			name: "a hunk cut short ends at the next file",
			text: "diff --git a/a b/a\n@@ -1,5 +1,5 @@\n a\ndiff --git a/b b/b\n",
			want: []scan.ChangedFile{
				{
					Path: "a", Status: scan.StatusModified,
					Hunks: hunks(scan.HunkShape{OldStart: 1, OldLines: 5, NewStart: 1, NewLines: 5}),
				},
				{Path: "b", Status: scan.StatusModified, Hunks: hunks()},
			},
		},
		{
			name: "text before the first file",
			text: "warning: something\n@@ -1 +1 @@\ndiff --git a/a b/a\n",
			want: []scan.ChangedFile{{Path: "a", Status: scan.StatusModified, Hunks: hunks()}},
		},
		{
			name: "a hunk header that cannot be read",
			text: "diff --git a/a b/a\n@@ -1 +1\n",
			want: []scan.ChangedFile{{Path: "a", Status: scan.StatusModified, Hunks: hunks()}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type hunkCapCase struct {
	name        string
	hunks       int
	wantPartial bool
}

func manyHunks(
	path string,
	count int,
) string {
	var text strings.Builder
	fmt.Fprintf(&text, "diff --git a/%[1]s b/%[1]s\n", path)
	for range count {
		text.WriteString("@@ -1 +1 @@\n-a\n+b\n")
	}
	return text.String()
}

func (tc hunkCapCase) run(t *testing.T) {
	got := scan.FilesOf(t, manyHunks("f", tc.hunks))[0]
	if len(got.Hunks) != maxHunks || got.IsPartial != tc.wantPartial {
		t.Fatalf("hunks = %d partial = %v", len(got.Hunks), got.IsPartial)
	}
	if got.Additions != tc.hunks || got.Deletions != tc.hunks {
		t.Fatalf("counts = +%d -%d, want every line counted", got.Additions, got.Deletions)
	}
}

func TestAFileHoldsAThousandHunksAndCountsAllItsLines(t *testing.T) {
	cases := []hunkCapCase{
		{name: "at the cap", hunks: maxHunks},
		{name: "past the cap", hunks: maxHunks + 5, wantPartial: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type pageCase struct {
	name  string
	limit int
	text  string
	want  int
	next  string
}

func (tc pageCase) run(t *testing.T) {
	page := scan.PageOf(t, tc.limit, tc.text)
	if len(page.Files) != tc.want {
		t.Fatalf("files = %d, want %d", len(page.Files), tc.want)
	}
	if tc.next == "" && page.Next != nil {
		t.Fatalf("next = %+v, want the end", page.Next)
	}
	if tc.next == "" {
		return
	}
	if want := (&scan.Position{Path: tc.next}); !reflect.DeepEqual(page.Next, want) {
		t.Fatalf("next = %+v, want %+v", page.Next, want)
	}
}

func manyFiles(
	count int,
	file func(path string) string,
) string {
	var text strings.Builder
	for index := range count {
		text.WriteString(file(fmt.Sprintf("f%02d", index)))
	}
	return text.String()
}

func TestAPageEndsWhereItIsFullAndNamesTheNextFile(t *testing.T) {
	small := func(path string) string { return manyHunks(path, 1) }
	empty := func(path string) string { return manyHunks(path, 0) }
	shattered := func(path string) string { return manyHunks(path, maxHunks) }
	long := func(path string) string {
		return fmt.Sprintf("diff --git a/%[1]s b/%[1]s\n@@ -0,0 +1,90000 @@\n", path) + strings.Repeat("+\n", 90000)
	}
	renamed := manyHunks("f00", 1) + "diff --git a/was b/now\nsimilarity index 90%\nrename from was\nrename to now\n@@ -1 +1 @@\n-a\n+b\n"
	cases := []pageCase{
		{name: "fewer files than it holds", limit: 3, text: manyFiles(2, small), want: 2},
		{name: "exactly what it holds", limit: 2, text: manyFiles(2, small), want: 2},
		{name: "more files than it holds", limit: 2, text: manyFiles(5, small), want: 2, next: "f02"},
		{name: "files without lines", limit: 2, text: manyFiles(5, empty), want: 2, next: "f02"},
		{name: "one file more, without lines", limit: 2, text: manyFiles(3, empty), want: 2, next: "f02"},
		{name: "the next file is a rename", limit: 1, text: renamed, want: 1, next: "now"},
		{name: "no room at all", limit: 0, text: manyFiles(1, small), next: "f00"},
		{name: "as many hunks as an answer holds", limit: 99, text: manyFiles(25, shattered), want: 20, next: "f20"},
		{name: "as many lines as a request reads", limit: 99, text: manyFiles(5, long), want: 3, next: "f03"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestALongFileCarriesThePartsItCanBeReadIn(t *testing.T) {
	head := "diff --git a/f b/f\n--- a/f\n+++ b/f\n@@ -1,2 +1,2 @@\n a\n-b\n\\ No newline at end of file\n+c\n@@ -9,0 +9,12000 @@\n"
	files := scan.FilesOf(t, head+strings.Repeat("+x\n", 12_000)+manyHunks("short", 2))

	want := []part.Part{
		{Offset: 0, Lines: 10_006, OldStart: 1, NewStart: 1, Context: 1, Added: 9_998, Removed: 1},
		{Offset: 10_006, Lines: 2_003, OldStart: 9, NewStart: 10_006, Added: 2_003},
	}
	if !slices.Equal(files[0].Parts, want) {
		t.Fatalf("parts = %+v, want %+v", files[0].Parts, want)
	}
	if files[1].Parts != nil {
		t.Fatalf("a short file has the parts %+v", files[1].Parts)
	}
}
