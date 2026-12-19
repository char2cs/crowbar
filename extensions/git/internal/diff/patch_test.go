package diff_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/diff"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/arg"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/hunk"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

func TestPatchReadsOneFile(t *testing.T) {
	repo := fake.NewRepo(t)
	base := repo.Git("rev-parse", "HEAD")
	repo.Write("a.txt", "a\nb\n")
	repo.Write("other.txt", "x\n")
	repo.Git("add", "other.txt")
	patch, err := diff.New(diff.NewExecGit(repo)).Patch(repo.Dir(), base, "a.txt", 0)
	if err != nil {
		t.Fatalf("patch: %v", err)
	}
	if !strings.Contains(patch.Text, "+b\n") {
		t.Fatalf("patch misses the change: %q", patch.Text)
	}
	if strings.Contains(patch.Text, "other.txt") {
		t.Fatalf("patch reads another file: %q", patch.Text)
	}
	if patch.Lines != strings.Count(patch.Text, "\n") || patch.Truncated {
		t.Fatalf("patch = %+v", patch)
	}
}

func TestPatchTreatsThePathAsLiteral(t *testing.T) {
	repo := fake.NewRepo(t)
	base := repo.Git("rev-parse", "HEAD")
	repo.Write("*.txt", "star\n")
	repo.Git("add", "--", "*.txt")
	repo.Write("a.txt", "a\nb\n")
	patch, err := diff.New(diff.NewExecGit(repo)).Patch(repo.Dir(), base, "*.txt", 0)
	if err != nil {
		t.Fatalf("patch: %v", err)
	}
	if !strings.Contains(patch.Text, "+star") || strings.Contains(patch.Text, "+b") {
		t.Fatalf("patch = %q", patch.Text)
	}
}

func TestPatchRefusesAnEmptyPath(t *testing.T) {
	repo := fake.NewRepo(t)
	var invalid arg.InvalidError
	if _, err := diff.New(diff.NewExecGit(repo)).Patch(repo.Dir(), "HEAD", "", 0); !errors.As(err, &invalid) {
		t.Fatalf("error = %v, want an invalid error", err)
	}
}

type hunkCutCase struct {
	name     string
	hunk     string
	maxLines int
	want     string
}

func (tc hunkCutCase) run(t *testing.T) {
	got := windowOf(t, tc.hunk, tc.maxLines)
	if got.Text != tc.want {
		t.Fatalf("text = %q, want %q", got.Text, tc.want)
	}
	if !got.Truncated {
		t.Fatal("patch is not truncated")
	}
	if got.Lines != strings.Count(tc.want, "\n") {
		t.Fatalf("lines = %d, want %d", got.Lines, strings.Count(tc.want, "\n"))
	}
}

func TestPatchWindowCutsAHunkAtTheLimit(t *testing.T) {
	cases := []hunkCutCase{
		{
			name:     "counts context additions and removals of the kept lines",
			hunk:     "@@ -5,4 +5,4 @@ ctx\n a\n-b\n+B\n c\n",
			maxLines: 4,
			want:     "@@ -5,2 +5,2 @@ ctx\n a\n-b\n+B\n",
		},
		{
			name:     "no newline marker weighs nothing",
			hunk:     "@@ -1,2 +1,2 @@\n-a\n\\ No newline at end of file\n+b\n c\n",
			maxLines: 4,
			want:     "@@ -1,1 +1,1 @@\n-a\n\\ No newline at end of file\n+b\n",
		},
		{
			name:     "kept lines without a change drop the hunk",
			hunk:     "@@ -1,3 +1,3 @@\n a\n b\n-c\n+d\n",
			maxLines: 3,
			want:     "",
		},
		{
			name:     "room for the header only drops the hunk",
			hunk:     "@@ -1,2 +1,2 @@\n-a\n+b\n",
			maxLines: 1,
			want:     "",
		},
		{
			name:     "malformed header drops the hunk",
			hunk:     "@@ nonsense\n-a\n+b\n c\n",
			maxLines: 3,
			want:     "",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

const windowDiff = "diff --git a/a.txt b/a.txt\n" +
	"--- a/a.txt\n" +
	"+++ b/a.txt\n" +
	"@@ -1,3 +1,3 @@\n" +
	" one\n" +
	"-two\n" +
	"+TWO\n" +
	"@@ -10,2 +10,3 @@ func f() {\n" +
	" ten\n" +
	"+eleven\n" +
	" twelve\n"

func windowOf(
	t *testing.T,
	text string,
	maxLines int,
) hunk.Patch {
	t.Helper()
	git := diff.NewFixedGit(cli.Result{Stdout: text})
	patch, err := diff.New(git).Patch("/repo", "base", "a.txt", maxLines)
	if err != nil {
		t.Fatalf("patch: %v", err)
	}
	return patch
}

func firstLines(
	text string,
	count int,
) string {
	return strings.Join(strings.SplitAfter(text, "\n")[:count], "")
}

type windowCase struct {
	name     string
	text     string
	maxLines int
	want     hunk.Patch
}

func (tc windowCase) run(t *testing.T) {
	if got := windowOf(t, tc.text, tc.maxLines); got != tc.want {
		t.Fatalf("patch = %+v, want %+v", got, tc.want)
	}
}

func TestPatchWindow(t *testing.T) {
	cutSecondHunk := strings.Join([]string{
		"diff --git a/a.txt b/a.txt", "--- a/a.txt", "+++ b/a.txt",
		"@@ -1,3 +1,3 @@", " one", "-two", "+TWO",
		"@@ -10,1 +10,2 @@ func f() {", " ten", "+eleven", "",
	}, "\n")
	cases := []windowCase{
		{name: "no limit returns every line", text: windowDiff, want: hunk.Patch{Text: windowDiff, Lines: 11}},
		{name: "limit above the size", text: windowDiff, maxLines: 50, want: hunk.Patch{Text: windowDiff, Lines: 11}},
		{name: "limit equal to the size", text: windowDiff, maxLines: 11, want: hunk.Patch{Text: windowDiff, Lines: 11}},
		{
			name:     "limit inside the second hunk cuts it and fixes its header",
			text:     windowDiff,
			maxLines: 10,
			want:     hunk.Patch{Text: cutSecondHunk, Lines: 10, Truncated: true},
		},
		{
			name:     "limit leaving no room for the next hunk drops it",
			text:     windowDiff,
			maxLines: 7,
			want:     hunk.Patch{Text: firstLines(windowDiff, 7), Lines: 7, Truncated: true},
		},
		{
			name:     "limit inside the second hunk without a change drops it",
			text:     windowDiff,
			maxLines: 9,
			want:     hunk.Patch{Text: firstLines(windowDiff, 7), Lines: 7, Truncated: true},
		},
		{
			name: "missing final newline is kept",
			text: "diff --git a/a.txt b/a.txt\n@@ -1 +1 @@\n-a\n+b",
			want: hunk.Patch{Text: "diff --git a/a.txt b/a.txt\n@@ -1 +1 @@\n-a\n+b", Lines: 4},
		},
		{name: "empty diff", maxLines: 10},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestPatchWindowStartsANewFileAfterAHunk(t *testing.T) {
	text := "diff --git a/a.txt b/a.txt\n@@ -1 +1 @@\n-a\n+b\ndiff --git a/b.txt b/b.txt\n@@ -1 +1 @@\n-c\n+d\n"
	want := hunk.Patch{Text: text, Lines: 8}
	if got := windowOf(t, text, 100); got != want {
		t.Fatalf("patch = %+v, want %+v", got, want)
	}
}
