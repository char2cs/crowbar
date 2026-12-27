package diff_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/diff"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/arg"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/commit"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/excerpt"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/hunk"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
)

func commitFile(
	repo *fake.Repo,
	name string,
	content string,
) {
	repo.Write(name, content)
	repo.Git("add", name)
	repo.Git("commit", "--quiet", "-m", name)
}

const emptyRepoStderr = "fatal: your current branch 'main' does not have any commits yet"

func messages(commits []commit.Commit) (subjects []string) {
	for _, record := range commits {
		subjects = append(subjects, record.Message)
	}
	return subjects
}

type logCase struct {
	name  string
	limit int
	skip  int
	want  []string
}

func (tc logCase) run(t *testing.T) {
	repo := fake.NewRepo(t)
	repo.Git("commit", "--quiet", "--allow-empty", "-m", "second", "-m", "details\nmore")
	repo.Git("commit", "--quiet", "--allow-empty", "-m", "third")
	commits, err := diff.New(diff.NewExecGit(repo)).Log(repo.Dir(), tc.limit, tc.skip)
	if err != nil {
		t.Fatalf("log: %v", err)
	}
	if got := messages(commits); !slices.Equal(got, tc.want) {
		t.Fatalf("messages = %v, want %v", got, tc.want)
	}
}

func TestLog(t *testing.T) {
	cases := []logCase{
		{name: "newest first", limit: 10, want: []string{"third", "second", "first"}},
		{name: "limit", limit: 2, want: []string{"third", "second"}},
		{name: "skip", limit: 10, skip: 1, want: []string{"second", "first"}},
		{name: "skip past the end", limit: 10, skip: 9},
		{name: "zero limit uses the default", want: []string{"third", "second", "first"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestLogFillsEveryField(t *testing.T) {
	repo := fake.NewRepo(t)
	repo.Git("commit", "--quiet", "--allow-empty", "-m", "second", "-m", "details\nmore")
	commits, err := diff.New(diff.NewExecGit(repo)).Log(repo.Dir(), 1, 0)
	if err != nil {
		t.Fatalf("log: %v", err)
	}
	hash := repo.Git("rev-parse", "HEAD")
	record := commits[0]
	if record.Hash != hash {
		t.Fatalf("hash = %q, want %q", record.Hash, hash)
	}
	if record.ShortHash == "" || !strings.HasPrefix(hash, record.ShortHash) {
		t.Fatalf("short hash = %q, want a prefix of %q", record.ShortHash, hash)
	}
	if record.Description != "details\nmore" {
		t.Fatalf("description = %q", record.Description)
	}
	if record.Author == "" || record.Date.IsZero() {
		t.Fatalf("commit = %+v", record)
	}
}

func TestLogAsksGitForTheWindow(t *testing.T) {
	git := diff.NewFixedGit(cli.Result{})
	if _, err := diff.New(git).Log("/repo", 0, 5); err != nil {
		t.Fatalf("log: %v", err)
	}
	if call := git.Calls()[0]; !strings.HasPrefix(call, "log --skip=5 --max-count=50 --format=") {
		t.Fatalf("git ran %q", call)
	}
}

func isEmptyList(commits []commit.Commit) bool {
	return commits != nil && len(commits) == 0
}

type logFailureCase struct {
	name      string
	git       *diff.ScriptedGit
	wantEmpty bool
	wantErr   bool
}

func (tc logFailureCase) run(t *testing.T) {
	commits, err := diff.New(tc.git).Log("/repo", 10, 0)
	if (err != nil) != tc.wantErr {
		t.Fatalf("error = %v, want error %v", err, tc.wantErr)
	}
	if tc.wantEmpty && !isEmptyList(commits) {
		t.Fatalf("commits = %#v, want an empty list", commits)
	}
}

func TestLogFailures(t *testing.T) {
	cases := []logFailureCase{
		{
			name:      "repository without commits",
			git:       diff.NewFixedGit(cli.Result{ExitCode: 128, Stderr: emptyRepoStderr}),
			wantEmpty: true,
		},
		{
			name:    "other git failure",
			git:     diff.NewFixedGit(cli.Result{ExitCode: 128, Stderr: "fatal: not a repository"}),
			wantErr: true,
		},
		{
			name:    "process failure",
			git:     diff.NewBrokenGit(errors.New("spawn failed")),
			wantErr: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

const (
	goodRecord = "\x1eaaaa\naa\nsubject\nbody line\nsecond line\n\x1fAda\nada@example.test\n2026-01-02T03:04:05+01:00\n"
	recordDate = "2026-01-02T03:04:05+01:00"
)

func encoded(
	t *testing.T,
	commits []commit.Commit,
) string {
	t.Helper()
	raw, err := codec.EncodeJSON(commits)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	return string(raw)
}

func recordTime(t *testing.T) time.Time {
	t.Helper()
	date, err := time.Parse(time.RFC3339, recordDate)
	if err != nil {
		t.Fatalf("date: %v", err)
	}
	return date
}

type recordCase struct {
	name   string
	stdout string
	want   func(date time.Time) []commit.Commit
}

func (tc recordCase) run(t *testing.T) {
	git := diff.NewFixedGit(cli.Result{Stdout: tc.stdout})
	got, err := diff.New(git).Log("/repo", 10, 0)
	if err != nil {
		t.Fatalf("log: %v", err)
	}
	want := tc.want(recordTime(t))
	if encoded(t, got) != encoded(t, want) {
		t.Fatalf("commits = %s, want %s", encoded(t, got), encoded(t, want))
	}
}

func fullCommit(date time.Time) []commit.Commit {
	return []commit.Commit{{
		Hash: "aaaa", ShortHash: "aa", Message: "subject", Description: "body line\nsecond line",
		Author: "Ada", Email: "ada@example.test", Date: date,
	}}
}

func bodilessCommit(date time.Time) []commit.Commit {
	return []commit.Commit{{Hash: "aaaa", ShortHash: "aa", Message: "subject", Author: "Ada", Date: date}}
}

func noCommits(time.Time) []commit.Commit {
	return []commit.Commit{}
}

func TestLogParsesRecords(t *testing.T) {
	cases := []recordCase{
		{name: "full record", stdout: goodRecord, want: fullCommit},
		{
			name:   "record without a body",
			stdout: "\x1eaaaa\naa\nsubject\n\n\x1fAda\n\n" + recordDate + "\n",
			want:   bodilessCommit,
		},
		{name: "empty records are skipped", stdout: "\x1e\n" + goodRecord, want: fullCommit},
		{name: "no output", want: noCommits},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type malformedCase struct {
	name   string
	stdout string
}

func (tc malformedCase) run(t *testing.T) {
	git := diff.NewFixedGit(cli.Result{Stdout: tc.stdout})
	if _, err := diff.New(git).Log("/repo", 10, 0); err == nil {
		t.Fatal("log accepted a malformed record")
	}
}

func TestLogRejectsMalformedRecords(t *testing.T) {
	cases := []malformedCase{
		{name: "missing field separator", stdout: "\x1eaaaa\naa\nsubject\nbody\n"},
		{name: "too few body lines", stdout: "\x1eaaaa\naa\n\x1fAda\nada\n" + recordDate + "\n"},
		{name: "too few meta lines", stdout: "\x1eaaaa\naa\nsubject\n\n\x1fAda\n"},
		{name: "bad date", stdout: "\x1eaaaa\naa\nsubject\n\n\x1fAda\nada\nyesterday\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestPatchReadsOneFile(t *testing.T) {
	repo := fake.NewRepo(t)
	base := repo.Git("rev-parse", "HEAD")
	repo.Write("a.txt", "a\nb\n")
	repo.Write("other.txt", "x\n")
	repo.Git("add", "other.txt")
	patch, err := diff.New(diff.NewExecGit(repo)).Patch(repo.Dir(), base, "a.txt", "", hunk.Span{})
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
	patch, err := diff.New(diff.NewExecGit(repo)).Patch(repo.Dir(), base, "*.txt", "", hunk.Span{})
	if err != nil {
		t.Fatalf("patch: %v", err)
	}
	if !strings.Contains(patch.Text, "+star") || strings.Contains(patch.Text, "+b") {
		t.Fatalf("patch = %q", patch.Text)
	}
}

type newFilePatchCase struct {
	name string
	path string
	text string
	want string
}

func (tc newFilePatchCase) run(t *testing.T) {
	repo := fake.NewRepo(t)
	base := repo.Git("rev-parse", "HEAD")
	repo.Write("other.txt", "x\n")
	repo.Write(tc.path, tc.text)
	patch, err := diff.New(diff.NewExecGit(repo)).Patch(repo.Dir(), base, tc.path, "", hunk.Span{})
	if err != nil {
		t.Fatalf("patch: %v", err)
	}
	if !strings.HasPrefix(patch.Text, "diff --git a/"+tc.path+" b/"+tc.path+"\nnew file mode 100644\n") {
		t.Fatalf("patch does not name the new file: %q", patch.Text)
	}
	if !strings.HasSuffix(patch.Text, tc.want) {
		t.Fatalf("patch = %q, want it to end with %q", patch.Text, tc.want)
	}
}

func TestPatchShowsAFileGitDoesNotTrackYet(t *testing.T) {
	cases := []newFilePatchCase{
		{name: "text", path: "new.txt", text: "n\nm\n", want: "@@ -0,0 +1,2 @@\n+n\n+m\n"},
		{name: "in a new folder", path: "dir/new.txt", text: "n\n", want: "@@ -0,0 +1 @@\n+n\n"},
		{name: "literal path", path: "*.txt", text: "star\n", want: "@@ -0,0 +1 @@\n+star\n"},
		{name: "leading dash", path: "-n.txt", text: "n\n", want: "@@ -0,0 +1 @@\n+n\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestPatchOfAnUnchangedFileIsEmpty(t *testing.T) {
	repo := fake.NewRepo(t)
	base := repo.Git("rev-parse", "HEAD")
	patch, err := diff.New(diff.NewExecGit(repo)).Patch(repo.Dir(), base, "a.txt", "", hunk.Span{})
	if err != nil || patch.Text != "" {
		t.Fatalf("patch = %+v, error %v, want an empty patch", patch, err)
	}
}

func TestPatchOfACommitLeavesNewFilesOut(t *testing.T) {
	repo := fake.NewRepo(t)
	base := repo.Git("rev-parse", "HEAD")
	repo.Write("new.txt", "n\n")
	patch, err := diff.New(diff.NewExecGit(repo)).Patch(repo.Dir(), base+"..HEAD", "new.txt", "", hunk.Span{})
	if err != nil || patch.Text != "" {
		t.Fatalf("patch = %+v, error %v, want an empty patch", patch, err)
	}
}

func TestPatchRefusesAnEmptyPath(t *testing.T) {
	repo := fake.NewRepo(t)
	var invalid arg.InvalidError
	if _, err := diff.New(diff.NewExecGit(repo)).Patch(repo.Dir(), "HEAD", "", "", hunk.Span{}); !errors.As(err, &invalid) {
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
	const header = "diff --git a/a.txt b/a.txt\n"
	got := windowOf(t, header+tc.hunk, tc.maxLines+1)
	want := header + tc.want
	if got.Text != want {
		t.Fatalf("text = %q, want %q", got.Text, want)
	}
	if !got.Truncated {
		t.Fatal("patch is not truncated")
	}
	if got.Lines != strings.Count(want, "\n") {
		t.Fatalf("lines = %d, want %d", got.Lines, strings.Count(want, "\n"))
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
	" three\n" +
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
	patch, err := diff.New(git).Patch("/repo", "base", "a.txt", "", hunk.Span{MaxLines: maxLines})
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
		"@@ -1,3 +1,3 @@", " one", "-two", "+TWO", " three",
		"@@ -10,1 +10,2 @@ func f() {", " ten", "+eleven", "",
	}, "\n")
	cases := []windowCase{
		{name: "no limit returns every line", text: windowDiff, want: hunk.Patch{Text: windowDiff, Lines: 12}},
		{name: "limit above the size", text: windowDiff, maxLines: 50, want: hunk.Patch{Text: windowDiff, Lines: 12}},
		{name: "limit equal to the size", text: windowDiff, maxLines: 12, want: hunk.Patch{Text: windowDiff, Lines: 12}},
		{
			name:     "limit inside the second hunk cuts it and fixes its header",
			text:     windowDiff,
			maxLines: 11,
			want:     hunk.Patch{Text: cutSecondHunk, Lines: 11, Truncated: true, Next: 11},
		},
		{
			name:     "limit leaving no room for the next hunk drops it",
			text:     windowDiff,
			maxLines: 8,
			want:     hunk.Patch{Text: firstLines(windowDiff, 8), Lines: 8, Truncated: true, Next: 8},
		},
		{
			name:     "limit inside the second hunk without a change drops it",
			text:     windowDiff,
			maxLines: 10,
			want:     hunk.Patch{Text: firstLines(windowDiff, 8), Lines: 8, Truncated: true, Next: 8},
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

type wholeCase struct {
	name     string
	before   string
	after    string
	maxLines int
	want     bool
}

func (tc wholeCase) run(t *testing.T) {
	repo := fake.NewRepo(t)
	commitFile(repo, "f.txt", tc.before)
	base := repo.Git("rev-parse", "HEAD")
	repo.Write("f.txt", tc.after)
	got, err := diff.New(diff.NewExecGit(repo)).Patch(repo.Dir(), base, "f.txt", "", hunk.Span{MaxLines: tc.maxLines})
	if err != nil {
		t.Fatalf("patch: %v", err)
	}
	if got.Whole != tc.want {
		t.Fatalf("whole = %v, want %v, patch:\n%s", got.Whole, tc.want, got.Text)
	}
}

func TestPatchSaysWhenItHoldsTheWholeFile(t *testing.T) {
	long := "1\n2\n3\n4\n5\n6\n7\n8\n9\n"
	cases := []wholeCase{
		{name: "one line", before: "a\n", after: "b\n", want: true},
		{name: "three lines follow the change", before: "1\n2\n3\n4\n", after: "x\n2\n3\n4\n", want: true},
		{name: "more lines follow the hunk", before: long, after: "x\n2\n3\n4\n5\n6\n7\n8\n9\n"},
		{name: "lines precede the hunk", before: long, after: "1\n2\n3\n4\n5\n6\n7\n8\nx\n"},
		{name: "cut short", before: "1\n2\n3\n", after: "x\ny\nz\n", maxLines: 2},
		{name: "no newline at the end", before: "1\n2", after: "1\nx", want: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestPatchOfARenamedFileShowsTheRename(t *testing.T) {
	repo := fake.NewRepo(t)
	commitFile(repo, "old.txt", "1\n2\n3\n4\n5\n")
	base := repo.Git("rev-parse", "HEAD")
	repo.Git("mv", "old.txt", "new.txt")
	repo.Write("new.txt", "1\n2\n3\n4\nfive\n")
	patch, err := diff.New(diff.NewExecGit(repo)).Patch(repo.Dir(), base, "new.txt", "old.txt", hunk.Span{})
	if err != nil {
		t.Fatalf("patch: %v", err)
	}
	for _, line := range []string{"rename from old.txt\n", "rename to new.txt\n", "-5\n+five\n"} {
		if !strings.Contains(patch.Text, line) {
			t.Fatalf("patch misses %q:\n%s", line, patch.Text)
		}
	}
}

func bodyRows(text string) (rows []string) {
	_, body, _ := strings.Cut(text, "@@ ")
	for _, line := range strings.Split(body, "\n")[1:] {
		if line != "" && !strings.HasPrefix(line, "@@ ") {
			rows = append(rows, line)
		}
	}
	return rows
}

func longText(line func(number int) string) string {
	var text strings.Builder
	for number := range 40_000 {
		text.WriteString(line(number))
	}
	return text.String()
}

func TestThePartsOfALongFileHoldEveryLineOnce(t *testing.T) {
	repo := fake.NewRepo(t)
	commitFile(repo, "long.txt", longText(func(number int) string { return fmt.Sprintf("line %d\n", number) }))
	base := repo.Git("rev-parse", "HEAD")
	repo.Write("long.txt", longText(func(number int) string {
		if number%9 == 0 || number > 30_000 {
			return fmt.Sprintf("other %d\n", number)
		}
		return fmt.Sprintf("line %d\n", number)
	}))
	reader := diff.New(diff.NewExecGit(repo))
	file, _, err := reader.File(repo.Dir(), base, "long.txt")
	if err != nil {
		t.Fatal(err)
	}

	var rows []string
	for _, part := range file.Parts {
		patch, partErr := reader.Patch(repo.Dir(), base, "long.txt", "", hunk.Span{Offset: part.Offset, MaxLines: part.Lines})
		if partErr != nil {
			t.Fatal(partErr)
		}
		read := bodyRows("@@ " + patch.Text)
		if part.Offset == 0 {
			read = bodyRows(patch.Text)
		}
		if want := part.Context + part.Added + part.Removed; len(read) != want {
			t.Fatalf("the part at %d has %d rows, want %d", part.Offset, len(read), want)
		}
		rows = append(rows, read...)
	}
	whole, err := reader.Patch(repo.Dir(), base, "long.txt", "", hunk.Span{})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(rows, bodyRows(whole.Text)) {
		t.Fatalf("the %d parts hold %d rows, not the %d rows of the file", len(file.Parts), len(rows), len(bodyRows(whole.Text)))
	}
}

type excerptCase struct {
	name string
	path string
	ref  string
	want string
}

func (tc excerptCase) run(t *testing.T) {
	repo := fake.NewRepo(t)
	repo.Write("a.txt", "a\nb\n")
	repo.Write("new.txt", "n\nm\n")
	got, err := diff.New(diff.NewExecGit(repo)).Excerpt(repo.Dir(), tc.ref, tc.path, "", excerpt.Place{Side: "new", Start: 2, Line: 2})
	if err != nil {
		t.Fatal(err)
	}
	_, rows, _ := strings.Cut(got.Text, "@@ ")
	if rows != tc.want {
		t.Fatalf("excerpt = %q, want %q", rows, tc.want)
	}
}

func TestExcerptReadsTheLinesAroundAPlace(t *testing.T) {
	cases := []excerptCase{
		{name: "a changed file", path: "a.txt", ref: "HEAD", want: "-1,1 +1,2 @@\n a\n+b\n"},
		{name: "a new file", path: "new.txt", ref: "HEAD", want: "-0,0 +1,2 @@\n+n\n+m\n"},
		{name: "a new file is not part of a commit", path: "new.txt", ref: "HEAD..HEAD"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
