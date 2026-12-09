package diff_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/diff"
)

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
) diff.Patch {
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
	want     diff.Patch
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
		{name: "no limit returns every line", text: windowDiff, want: diff.Patch{Text: windowDiff, Lines: 11}},
		{name: "limit above the size", text: windowDiff, maxLines: 50, want: diff.Patch{Text: windowDiff, Lines: 11}},
		{name: "limit equal to the size", text: windowDiff, maxLines: 11, want: diff.Patch{Text: windowDiff, Lines: 11}},
		{
			name:     "limit inside the second hunk cuts it and fixes its header",
			text:     windowDiff,
			maxLines: 10,
			want:     diff.Patch{Text: cutSecondHunk, Lines: 10, Truncated: true},
		},
		{
			name:     "limit leaving no room for the next hunk drops it",
			text:     windowDiff,
			maxLines: 7,
			want:     diff.Patch{Text: firstLines(windowDiff, 7), Lines: 7, Truncated: true},
		},
		{
			name:     "limit inside the second hunk without a change drops it",
			text:     windowDiff,
			maxLines: 9,
			want:     diff.Patch{Text: firstLines(windowDiff, 7), Lines: 7, Truncated: true},
		},
		{
			name: "missing final newline is kept",
			text: "diff --git a/a.txt b/a.txt\n@@ -1 +1 @@\n-a\n+b",
			want: diff.Patch{Text: "diff --git a/a.txt b/a.txt\n@@ -1 +1 @@\n-a\n+b", Lines: 4},
		},
		{name: "empty diff", maxLines: 10},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestPatchWindowStartsANewFileAfterAHunk(t *testing.T) {
	text := "diff --git a/a.txt b/a.txt\n@@ -1 +1 @@\n-a\n+b\ndiff --git a/b.txt b/b.txt\n@@ -1 +1 @@\n-c\n+d\n"
	want := diff.Patch{Text: text, Lines: 8}
	if got := windowOf(t, text, 100); got != want {
		t.Fatalf("patch = %+v, want %+v", got, want)
	}
}
