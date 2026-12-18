package diff_test

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/diff"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

type outlineCase struct {
	name  string
	setup func(repo *fake.Repo)
	want  []scan.FileOutline
}

func (tc outlineCase) run(t *testing.T) {
	repo := fake.NewRepo(t)
	base := repo.Git("rev-parse", "HEAD")
	tc.setup(repo)
	got, err := diff.New(diff.NewExecGit(repo)).Outline(repo.Dir(), base)
	if err != nil {
		t.Fatalf("outline: %v", err)
	}
	if !reflect.DeepEqual(got, tc.want) {
		t.Fatalf("outline = %+v, want %+v", got, tc.want)
	}
}

func TestOutline(t *testing.T) {
	cases := []outlineCase{
		{
			name:  "modified file",
			setup: func(repo *fake.Repo) { repo.Write("a.txt", "a\nb\n") },
			want: []scan.FileOutline{{
				Path: "a.txt", Hunks: []scan.HunkShape{{OldStart: 1, OldLines: 1, NewStart: 1, NewLines: 2}},
			}},
		},
		{
			name:  "committed new file",
			setup: func(repo *fake.Repo) { commitFile(repo, "b.txt", "1\n2\n3\n") },
			want: []scan.FileOutline{{
				Path: "b.txt", Hunks: []scan.HunkShape{{NewStart: 1, NewLines: 3}},
			}},
		},
		{
			name:  "binary file",
			setup: func(repo *fake.Repo) { commitFile(repo, "img.bin", "\x00\x01") },
			want:  []scan.FileOutline{{Path: "img.bin", Hunks: []scan.HunkShape{}, IsBinary: true}},
		},
		{
			name:  "pure rename",
			setup: func(repo *fake.Repo) { repo.Git("mv", "a.txt", "b.txt") },
			want:  []scan.FileOutline{{Path: "b.txt", OldPath: "a.txt", Hunks: []scan.HunkShape{}}},
		},
		{
			name:  "untracked files are not part of the diff",
			setup: func(repo *fake.Repo) { repo.Write("new.txt", "n\n") },
			want:  []scan.FileOutline{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestRangeOutlineReadsTheCommittedRange(t *testing.T) {
	repo := fake.NewRepo(t)
	base := repo.Git("rev-parse", "HEAD")
	commitFile(repo, "b.txt", "1\n")
	repo.Write("a.txt", "dirty\n")
	got, err := diff.New(diff.NewExecGit(repo)).RangeOutline(repo.Dir(), base+"..HEAD")
	if err != nil {
		t.Fatalf("range outline: %v", err)
	}
	want := []scan.FileOutline{{Path: "b.txt", Hunks: []scan.HunkShape{{NewStart: 1, NewLines: 1}}}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("range outline = %+v, want %+v", got, want)
	}
}

type headerPathCase struct {
	name   string
	header string
	want   string
}

func (tc headerPathCase) run(t *testing.T) {
	files := outlineOf(t, tc.header+"\n")
	if len(files) != 1 {
		t.Fatalf("outline has %d files, want 1", len(files))
	}
	if files[0].Path != tc.want {
		t.Fatalf("path = %q, want %q", files[0].Path, tc.want)
	}
}

func TestOutlineReadsThePathOfTheDiffHeader(t *testing.T) {
	cases := []headerPathCase{
		{name: "plain", header: "diff --git a/dir/f.txt b/dir/f.txt", want: "dir/f.txt"},
		{name: "quoted with an octal escape", header: `diff --git "a/\303\251.txt" "b/\303\251.txt"`, want: "é.txt"},
		{name: "quoted with a space", header: `diff --git "a/my file.txt" "b/my file.txt"`, want: "my file.txt"},
		{name: "no new side", header: "diff --git something", want: "something"},
		{name: "quote that cannot be unquoted", header: `diff --git "a/x" "b/\q"`, want: `"b/\q"`},
		{name: "unquoted side directory kept", header: "diff --git c/f.txt d/f.txt", want: "c/f.txt d/f.txt"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type sidePathCase struct {
	name     string
	lines    string
	wantPath string
	wantOld  string
}

func (tc sidePathCase) run(t *testing.T) {
	files := outlineOf(t, tc.lines)
	if len(files) != 1 {
		t.Fatalf("outline has %d files, want 1", len(files))
	}
	if files[0].Path != tc.wantPath {
		t.Fatalf("path = %q, want %q", files[0].Path, tc.wantPath)
	}
	if files[0].OldPath != tc.wantOld {
		t.Fatalf("old path = %q, want %q", files[0].OldPath, tc.wantOld)
	}
}

func TestOutlineReadsRenameAndNewSidePaths(t *testing.T) {
	cases := []sidePathCase{
		{
			name:     "new side wins over the diff header",
			lines:    "diff --git a/x b/x\n+++ b/real.txt\n",
			wantPath: "real.txt",
		},
		{
			name:     "dev null new side is ignored",
			lines:    "diff --git a/gone.txt b/gone.txt\n+++ /dev/null\n",
			wantPath: "gone.txt",
		},
		{
			name:     "quoted rename",
			lines:    "diff --git a/x b/x\nrename from \"a b.txt\"\nrename to \"c d.txt\"\n",
			wantPath: "c d.txt",
			wantOld:  "a b.txt",
		},
		{
			name:     "quoted new side",
			lines:    "diff --git a/x b/x\n+++ \"b/\\303\\251.txt\"\n",
			wantPath: "é.txt",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type hunkHeaderCase struct {
	name   string
	header string
	want   []scan.HunkShape
}

func (tc hunkHeaderCase) run(t *testing.T) {
	files := outlineOf(t, "diff --git a/a.txt b/a.txt\n"+tc.header+"\n")
	if len(files) != 1 {
		t.Fatalf("outline has %d files, want 1", len(files))
	}
	if !slices.Equal(files[0].Hunks, tc.want) {
		t.Fatalf("hunks = %+v, want %+v", files[0].Hunks, tc.want)
	}
}

func TestOutlineParsesHunkHeaders(t *testing.T) {
	cases := []hunkHeaderCase{
		{
			name:   "both counts",
			header: "@@ -3,2 +4,5 @@",
			want:   []scan.HunkShape{{OldStart: 3, OldLines: 2, NewStart: 4, NewLines: 5}},
		},
		{
			name:   "implicit counts",
			header: "@@ -3 +4 @@ func main() {",
			want:   []scan.HunkShape{{OldStart: 3, OldLines: 1, NewStart: 4, NewLines: 1}},
		},
		{
			name:   "empty old side",
			header: "@@ -0,0 +1,3 @@",
			want:   []scan.HunkShape{{NewStart: 1, NewLines: 3}},
		},
		{name: "missing terminator", header: "@@ -1 +1", want: []scan.HunkShape{}},
		{name: "too many ranges", header: "@@ -1 +1 +2 @@", want: []scan.HunkShape{}},
		{name: "swapped signs", header: "@@ +1 -1 @@", want: []scan.HunkShape{}},
		{name: "non numeric start", header: "@@ -a +1 @@", want: []scan.HunkShape{}},
		{name: "non numeric count", header: "@@ -1,x +1 @@", want: []scan.HunkShape{}},
		{name: "non numeric new count", header: "@@ -1 +1,x @@", want: []scan.HunkShape{}},
		{name: "bare sign", header: "@@ - +1 @@", want: []scan.HunkShape{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

const maxHunks = 1000

func outlineOf(
	t *testing.T,
	text string,
) []scan.FileOutline {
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
	want []scan.FileOutline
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
			want: []scan.FileOutline{},
		},
		{
			name: "deleted file keeps the path of the diff header",
			text: "diff --git a/gone.txt b/gone.txt\ndeleted file mode 100644\n--- a/gone.txt\n+++ /dev/null\n@@ -1,2 +0,0 @@\n-a\n-b\n",
			want: []scan.FileOutline{{Path: "gone.txt", Hunks: []scan.HunkShape{{OldStart: 1, OldLines: 2}}}},
		},
		{
			name: "binary file",
			text: "diff --git a/img.png b/img.png\nBinary files a/img.png and b/img.png differ\n",
			want: []scan.FileOutline{{Path: "img.png", Hunks: []scan.HunkShape{}, IsBinary: true}},
		},
		{
			name: "rename carries both paths",
			text: "diff --git a/old.txt b/new.txt\nsimilarity index 90%\nrename from old.txt\nrename to new.txt\n@@ -1 +1 @@\n-a\n+b\n",
			want: []scan.FileOutline{{Path: "new.txt", OldPath: "old.txt", Hunks: []scan.HunkShape{{OldStart: 1, OldLines: 1, NewStart: 1, NewLines: 1}}}},
		},
		{
			name: "body lines that look like headers do not start a file",
			text: "diff --git a/a.txt b/a.txt\n@@ -1,2 +1,2 @@\n-diff --git a/fake b/fake\n+diff --git a/fake b/fake\n",
			want: []scan.FileOutline{{Path: "a.txt", Hunks: []scan.HunkShape{{OldStart: 1, OldLines: 2, NewStart: 1, NewLines: 2}}}},
		},
		{
			name: "no newline marker does not consume the hunk",
			text: "diff --git a/a.txt b/a.txt\n@@ -1 +1 @@\n-a\n\\ No newline at end of file\n+b\n\\ No newline at end of file\ndiff --git a/b.txt b/b.txt\n",
			want: []scan.FileOutline{
				{Path: "a.txt", Hunks: []scan.HunkShape{{OldStart: 1, OldLines: 1, NewStart: 1, NewLines: 1}}},
				{Path: "b.txt", Hunks: []scan.HunkShape{}},
			},
		},
		{
			name: "a short hunk ends at the next header",
			text: "diff --git a/a.txt b/a.txt\n@@ -1,5 +1,5 @@\n a\ndiff --git a/b.txt b/b.txt\n",
			want: []scan.FileOutline{
				{Path: "a.txt", Hunks: []scan.HunkShape{{OldStart: 1, OldLines: 5, NewStart: 1, NewLines: 5}}},
				{Path: "b.txt", Hunks: []scan.HunkShape{}},
			},
		},
		{
			name: "empty line inside a hunk counts as context",
			text: "diff --git a/a.txt b/a.txt\n@@ -1,2 +1,2 @@\n\n a\ndiff --git a/b.txt b/b.txt\n",
			want: []scan.FileOutline{
				{Path: "a.txt", Hunks: []scan.HunkShape{{OldStart: 1, OldLines: 2, NewStart: 1, NewLines: 2}}},
				{Path: "b.txt", Hunks: []scan.HunkShape{}},
			},
		},
		{
			name: "lines before the first file are ignored",
			text: "warning: something\n@@ -1 +1 @@\ndiff --git a/a.txt b/a.txt\n",
			want: []scan.FileOutline{{Path: "a.txt", Hunks: []scan.HunkShape{}}},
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
