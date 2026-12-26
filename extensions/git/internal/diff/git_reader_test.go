package diff_test

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/diff"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/arg"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/commit"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/hunk"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/summary"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
)

func countCalls(
	calls []string,
	fragment string,
) (matched int) {
	for _, call := range calls {
		if strings.Contains(call, fragment) {
			matched++
		}
	}
	return matched
}

type cachingCase struct {
	name     string
	fragment string
	read     read
	suffix   string
	mutate   func(repo *fake.Repo)
	want     int
}

func (tc cachingCase) run(t *testing.T) {
	repo := fake.NewRepo(t)
	base := repo.Git("rev-parse", "HEAD")
	commitFile(repo, "b.txt", "1\n")
	git := diff.NewRecordingGit(diff.NewExecGit(repo))
	reader := diff.New(git)
	for range 2 {
		if err := tc.read(reader, repo.Dir(), base+tc.suffix); err != nil {
			t.Fatalf("read: %v", err)
		}
		if tc.mutate != nil {
			tc.mutate(repo)
		}
	}
	if got := countCalls(git.Calls(), tc.fragment); got != tc.want {
		t.Fatalf("%q ran %d times, want %d (calls %v)", tc.fragment, got, tc.want, git.Calls())
	}
}

func TestReaderCachesReadsOfACleanTree(t *testing.T) {
	cases := []cachingCase{
		{name: "committed counts of a clean tree", fragment: "--numstat", read: readFiles, want: 1},
		{name: "outline of a clean tree", fragment: "diff -M -U3", read: readOutline, want: 1},
		{name: "outline of a commit range", fragment: "diff -M -U3", read: readRangeOutline, suffix: "..HEAD", want: 1},
		{
			name:     "outline of a dirty tree is read again",
			fragment: "diff -M -U3",
			read:     readOutline,
			mutate:   func(repo *fake.Repo) { repo.Write("b.txt", "changed\n") },
			want:     2,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestReaderCachedOutlineIsNotSharedWithCallers(t *testing.T) {
	repo := fake.NewRepo(t)
	base := repo.Git("rev-parse", "HEAD")
	commitFile(repo, "b.txt", "1\n")
	reader := diff.New(diff.NewExecGit(repo))
	first, err := reader.RangeOutline(repo.Dir(), base+"..HEAD")
	if err != nil {
		t.Fatalf("outline: %v", err)
	}
	first[0].Path = "tampered"
	second, err := reader.RangeOutline(repo.Dir(), base+"..HEAD")
	if err != nil {
		t.Fatalf("outline again: %v", err)
	}
	want := []scan.FileOutline{{Path: "b.txt", Hunks: []scan.HunkShape{{NewStart: 1, NewLines: 1}}}}
	if !reflect.DeepEqual(second, want) {
		t.Fatalf("outline = %+v, want %+v", second, want)
	}
}

const cacheCapacity = 32

type evictionCase struct {
	name string
	ref  string
	want int
}

func (tc evictionCase) run(t *testing.T) {
	git := diff.NewFixedGit(cli.Result{})
	reader := diff.New(git)
	for i := 0; i <= cacheCapacity; i++ {
		if _, err := reader.RangeOutline("/repo", fmt.Sprintf("ref%d", i)); err != nil {
			t.Fatalf("outline %d: %v", i, err)
		}
	}
	before := len(git.Calls())
	if _, err := reader.RangeOutline("/repo", tc.ref); err != nil {
		t.Fatalf("outline: %v", err)
	}
	if got := len(git.Calls()) - before; got != tc.want {
		t.Fatalf("git ran %d times, want %d", got, tc.want)
	}
}

func TestCacheEvictsTheOldestEntryPastItsCapacity(t *testing.T) {
	cases := []evictionCase{
		{name: "newest entry is kept", ref: fmt.Sprintf("ref%d", cacheCapacity), want: 0},
		{name: "oldest entry is read again", ref: "ref0", want: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestCacheDoesNotKeepFailedReads(t *testing.T) {
	git := diff.NewFixedGit(cli.Result{ExitCode: 128, Stderr: "bad"})
	reader := diff.New(git)
	for range 2 {
		if _, err := reader.RangeOutline("/repo", "ref"); err == nil {
			t.Fatal("outline succeeded on a failing diff")
		}
	}
	if got := len(git.Calls()); got != 2 {
		t.Fatalf("git ran %d times, want 2", got)
	}
}

func commitFile(
	repo *fake.Repo,
	name string,
	content string,
) {
	repo.Write(name, content)
	repo.Git("add", name)
	repo.Git("commit", "--quiet", "-m", name)
}

type filesCase struct {
	name  string
	setup func(repo *fake.Repo)
	want  []summary.Summary
}

func (tc filesCase) run(t *testing.T) {
	repo := fake.NewRepo(t)
	base := repo.Git("rev-parse", "HEAD")
	tc.setup(repo)
	got, err := diff.New(diff.NewExecGit(repo)).Files(repo.Dir(), base)
	if err != nil {
		t.Fatalf("files: %v", err)
	}
	if !slices.Equal(got, tc.want) {
		t.Fatalf("files = %+v, want %+v", got, tc.want)
	}
}

func TestFiles(t *testing.T) {
	cases := []filesCase{
		{
			name:  "committed addition",
			setup: func(repo *fake.Repo) { commitFile(repo, "b.txt", "1\n2\n3\n") },
			want:  []summary.Summary{{Path: "b.txt", Status: summary.StatusAdded, Additions: 3}},
		},
		{
			name: "staged modification",
			setup: func(repo *fake.Repo) {
				repo.Write("a.txt", "a\nb\n")
				repo.Git("add", "a.txt")
			},
			want: []summary.Summary{{Path: "a.txt", Status: summary.StatusModified, Additions: 1, Uncommitted: true, Staged: true}},
		},
		{
			name: "unstaged modification and untracked file",
			setup: func(repo *fake.Repo) {
				repo.Write("a.txt", "x\n")
				repo.Write("new.txt", "n\n")
			},
			want: []summary.Summary{
				{Path: "a.txt", Status: summary.StatusModified, Additions: 1, Deletions: 1, Uncommitted: true},
				{Path: "new.txt", Status: summary.StatusUntracked, Uncommitted: true},
			},
		},
		{
			name:  "staged rename",
			setup: func(repo *fake.Repo) { repo.Git("mv", "a.txt", "b.txt") },
			want: []summary.Summary{{
				Path: "b.txt", OldPath: "a.txt", Status: summary.StatusRenamed, Uncommitted: true, Staged: true,
			}},
		},
		{
			name:  "staged deletion",
			setup: func(repo *fake.Repo) { repo.Git("rm", "--quiet", "a.txt") },
			want: []summary.Summary{
				{Path: "a.txt", Status: summary.StatusDeleted, Deletions: 1, Uncommitted: true, Staged: true},
			},
		},
		{
			name:  "binary file counts as minus one",
			setup: func(repo *fake.Repo) { commitFile(repo, "img.bin", "\x00\x01\x02") },
			want:  []summary.Summary{{Path: "img.bin", Status: summary.StatusAdded, Additions: -1, Deletions: -1}},
		},
		{
			name:  "path with a space",
			setup: func(repo *fake.Repo) { repo.Write("my file.txt", "x\n") },
			want:  []summary.Summary{{Path: "my file.txt", Status: summary.StatusUntracked, Uncommitted: true}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestRangeFilesIgnoresTheWorkingTree(t *testing.T) {
	repo := fake.NewRepo(t)
	base := repo.Git("rev-parse", "HEAD")
	commitFile(repo, "b.txt", "1\n2\n")
	repo.Write("a.txt", "dirty\n")
	repo.Write("untracked.txt", "u\n")
	got, err := diff.New(diff.NewExecGit(repo)).RangeFiles(repo.Dir(), base+"..HEAD")
	if err != nil {
		t.Fatalf("range files: %v", err)
	}
	want := []summary.Summary{{Path: "b.txt", Status: summary.StatusAdded, Additions: 2}}
	if !slices.Equal(got, want) {
		t.Fatalf("range files = %+v, want %+v", got, want)
	}
}

const (
	pathspecFiles  = 1500
	pathspecPrefix = ":(top,literal)"
	pathPadding    = 90
	headCommit     = "abc\n"
)

func manyPaths() (paths []string) {
	paths = make([]string, pathspecFiles)
	for i := range paths {
		paths[i] = fmt.Sprintf("dir/%04d-%s", i, strings.Repeat("x", pathPadding))
	}
	return paths
}

type recountGit struct {
	listing string
	chunks  [][]string
}

func (g *recountGit) reply(args []string) (
	out cli.Result,
	err error,
) {
	switch {
	case args[0] == "rev-parse":
		return cli.Result{Stdout: headCommit}, nil
	case slices.Contains(args, "--name-status"):
		return cli.Result{Stdout: g.listing}, nil
	case isRecount(args):
		return g.recount(args), nil
	}
	return cli.Result{}, nil
}

func isRecount(args []string) bool {
	return slices.Contains(args, "--numstat") && !slices.Contains(args, "abc")
}

func (g *recountGit) recount(args []string) (out cli.Result) {
	specs := args[slices.Index(args, "--")+1:]
	g.chunks = append(g.chunks, specs)
	var counted strings.Builder
	for _, spec := range specs {
		counted.WriteString("1\t0\t" + strings.TrimPrefix(spec, pathspecPrefix) + "\x00")
	}
	return cli.Result{Stdout: counted.String()}
}

func (g *recountGit) recounted() (paths []string) {
	for _, chunk := range g.chunks {
		for _, spec := range chunk {
			paths = append(paths, strings.TrimPrefix(spec, pathspecPrefix))
		}
	}
	return paths
}

func TestFilesChunkTheRecountOfStaleFiles(t *testing.T) {
	paths := manyPaths()
	var listing strings.Builder
	for _, path := range paths {
		listing.WriteString("M\x00" + path + "\x00")
	}
	recorder := &recountGit{listing: listing.String()}
	files, err := diff.New(diff.NewFuncGit(recorder.reply)).Files("/repo", "base")
	if err != nil {
		t.Fatalf("files: %v", err)
	}
	if len(recorder.chunks) < 2 {
		t.Fatalf("recount ran in %d chunks, want at least 2", len(recorder.chunks))
	}
	if !slices.Equal(recorder.recounted(), paths) {
		t.Fatalf("recounted %d paths, want %d in order", len(recorder.recounted()), len(paths))
	}
	for _, file := range files {
		if file.Additions != 1 {
			t.Fatalf("%s additions = %d, want 1", file.Path, file.Additions)
		}
	}
}

func TestFilesFailWhenTheRecountFails(t *testing.T) {
	git := diff.NewScriptedGit(map[string]cli.Result{
		statusKey:                          {},
		"rev-parse HEAD":                   {Stdout: headCommit},
		"diff --name-status -M -z base --": {Stdout: nul("M", "a.txt")},
		"diff --numstat -M -z base abc --": {},
		"diff --numstat -M -z base -- " + pathspecPrefix + "a.txt": {ExitCode: 128, Stderr: "fatal: bad"},
	})
	if _, err := diff.New(git).Files("/repo", "base"); err == nil {
		t.Fatal("files succeeded on a failing recount")
	}
}

const (
	rangeNameStatusKey = "diff --name-status -M -z base..HEAD --"
	rangeNumstatKey    = "diff --numstat -M -z base..HEAD --"
)

type nameStatusCase struct {
	name   string
	stdout string
	want   []summary.Summary
}

func (tc nameStatusCase) run(t *testing.T) {
	git := diff.NewScriptedGit(map[string]cli.Result{
		rangeNameStatusKey: {Stdout: tc.stdout},
		rangeNumstatKey:    {},
	})
	got, err := diff.New(git).RangeFiles("/repo", "base..HEAD")
	if err != nil {
		t.Fatalf("range files: %v", err)
	}
	if !slices.Equal(got, tc.want) {
		t.Fatalf("files = %+v, want %+v", got, tc.want)
	}
}

func TestRangeFilesParsesNameStatus(t *testing.T) {
	cases := []nameStatusCase{
		{
			name:   "every status letter",
			stdout: nul("A", "a.txt", "D", "d.txt", "M", "m.txt", "T", "t.txt", "R087", "old.txt", "new.txt", "C100", "src.txt", "copy.txt"),
			want: []summary.Summary{
				{Path: "a.txt", Status: summary.StatusAdded},
				{Path: "d.txt", Status: summary.StatusDeleted},
				{Path: "m.txt", Status: summary.StatusModified},
				{Path: "t.txt", Status: summary.StatusModified},
				{Path: "new.txt", OldPath: "old.txt", Status: summary.StatusRenamed},
				{Path: "copy.txt", OldPath: "src.txt", Status: summary.StatusRenamed},
			},
		},
		{
			name:   "rename without both paths falls back to a plain entry",
			stdout: "R100\x00only.txt",
			want:   []summary.Summary{{Path: "only.txt", Status: summary.StatusRenamed}},
		},
		{
			name:   "code without a path",
			stdout: "D",
			want:   []summary.Summary{{Status: summary.StatusDeleted}},
		},
		{
			name:   "empty output",
			stdout: "",
			want:   []summary.Summary{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type numstatCase struct {
	name    string
	numstat string
	want    []summary.Summary
}

func (tc numstatCase) run(t *testing.T) {
	git := diff.NewScriptedGit(map[string]cli.Result{
		rangeNameStatusKey: {Stdout: nul("M", "a.txt", "M", "b.txt")},
		rangeNumstatKey:    {Stdout: tc.numstat},
	})
	got, err := diff.New(git).RangeFiles("/repo", "base..HEAD")
	if err != nil {
		t.Fatalf("range files: %v", err)
	}
	if !slices.Equal(got, tc.want) {
		t.Fatalf("files = %+v, want %+v", got, tc.want)
	}
}

func TestRangeFilesParsesNumstat(t *testing.T) {
	cases := []numstatCase{
		{
			name:    "plain counts",
			numstat: nul("3\t1\ta.txt", "0\t4\tb.txt"),
			want: []summary.Summary{
				{Path: "a.txt", Status: summary.StatusModified, Additions: 3, Deletions: 1},
				{Path: "b.txt", Status: summary.StatusModified, Deletions: 4},
			},
		},
		{
			name:    "binary counts as minus one",
			numstat: nul("-\t-\ta.txt"),
			want: []summary.Summary{
				{Path: "a.txt", Status: summary.StatusModified, Additions: -1, Deletions: -1},
				{Path: "b.txt", Status: summary.StatusModified},
			},
		},
		{
			name:    "renames carry both paths after the counts",
			numstat: "5\t2\t\x00a.txt\x00b.txt\x00",
			want: []summary.Summary{
				{Path: "a.txt", Status: summary.StatusModified},
				{Path: "b.txt", Status: summary.StatusModified, Additions: 5, Deletions: 2},
			},
		},
		{
			name:    "unreadable entries count nothing",
			numstat: nul("x\ty\ta.txt", "garbage", "7\t7\t"),
			want: []summary.Summary{
				{Path: "a.txt", Status: summary.StatusModified},
				{Path: "b.txt", Status: summary.StatusModified},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type staleCase struct {
	name   string
	commit func(repo *fake.Repo)
	edit   func(repo *fake.Repo)
	path   string
	want   int
}

func (tc staleCase) run(t *testing.T) {
	repo := fake.NewRepo(t)
	base := repo.Git("rev-parse", "HEAD")
	tc.commit(repo)
	reader := diff.New(diff.NewExecGit(repo))
	if _, err := reader.Files(repo.Dir(), base); err != nil {
		t.Fatalf("first files: %v", err)
	}
	tc.edit(repo)
	files, err := reader.Files(repo.Dir(), base)
	if err != nil {
		t.Fatalf("second files: %v", err)
	}
	for _, file := range files {
		if file.Path == tc.path && file.Additions == tc.want {
			return
		}
	}
	t.Fatalf("files = %+v, want %s with %d additions", files, tc.path, tc.want)
}

func TestFilesRecountFilesTheCachedCountsCannotAnswer(t *testing.T) {
	cases := []staleCase{
		{
			name:   "file edited after the committed counts were cached",
			commit: func(repo *fake.Repo) { commitFile(repo, "b.txt", "1\n2\n") },
			edit:   func(repo *fake.Repo) { repo.Write("b.txt", "1\n2\n3\n4\n5\n") },
			path:   "b.txt",
			want:   5,
		},
		{
			name:   "file whose name git would quote",
			commit: func(repo *fake.Repo) { commitFile(repo, "é.txt", "1\n2\n") },
			edit:   func(repo *fake.Repo) {},
			path:   "é.txt",
			want:   2,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

const (
	statusKey     = "status --porcelain=v2 -z"
	nameStatusKey = "diff --name-status -M -z base --"
	numstatKey    = "diff --numstat -M -z base --"
	newFilesKey   = "ls-files --others --exclude-standard -z"
	statusEntry   = " N... 100644 100644 100644 aaaa bbbb "
)

func nul(records ...string) string {
	return strings.Join(records, "\x00") + "\x00"
}

type workingTreeCase struct {
	name       string
	status     cli.Result
	nameStatus string
	want       []summary.Summary
}

func (tc workingTreeCase) run(t *testing.T) {
	git := diff.NewScriptedGit(map[string]cli.Result{
		statusKey:     tc.status,
		newFilesKey:   {Stdout: nul("a.txt", "dir/one.txt", "dir/two.txt", "new file.txt")},
		nameStatusKey: {Stdout: tc.nameStatus},
		numstatKey:    {},
	})
	got, err := diff.New(git).Files("/repo", "base")
	if err != nil {
		t.Fatalf("files: %v", err)
	}
	if !slices.Equal(got, tc.want) {
		t.Fatalf("files = %+v, want %+v", got, tc.want)
	}
}

func TestFilesMergeTheWorkingTree(t *testing.T) {
	cases := []workingTreeCase{
		{
			name: "staged and unstaged marks",
			status: cli.Result{Stdout: nul(
				"1 .M"+statusEntry+"a.txt",
				"1 M."+statusEntry+"b.txt",
				"1 MM"+statusEntry+"c.txt",
				"1 .."+statusEntry+"clean.txt",
			)},
			nameStatus: nul("M", "a.txt", "M", "b.txt", "M", "c.txt"),
			want: []summary.Summary{
				{Path: "a.txt", Status: summary.StatusModified, Uncommitted: true},
				{Path: "b.txt", Status: summary.StatusModified, Uncommitted: true, Staged: true},
				{Path: "c.txt", Status: summary.StatusModified, Uncommitted: true, Staged: true},
			},
		},
		{
			name: "renamed and unmerged entries",
			status: cli.Result{Stdout: nul(
				"2 R."+statusEntry+"R100 new name.txt", "old.txt",
				"u UU N... 100644 100644 100644 100644 aaaa bbbb cccc conflict.txt",
				"2 .R"+statusEntry+"R100 moved.txt", "was.txt",
			)},
			nameStatus: nul("R100", "old.txt", "new name.txt", "M", "conflict.txt", "R100", "was.txt", "moved.txt"),
			want: []summary.Summary{
				{Path: "new name.txt", OldPath: "old.txt", Status: summary.StatusRenamed, Uncommitted: true, Staged: true},
				{Path: "conflict.txt", Status: summary.StatusModified, Uncommitted: true},
				{Path: "moved.txt", OldPath: "was.txt", Status: summary.StatusRenamed, Uncommitted: true},
			},
		},
		{
			name:       "untracked entries are appended once",
			status:     cli.Result{Stdout: nul("? dir/", "? new file.txt", "? a.txt", "ignored line")},
			nameStatus: nul("A", "a.txt"),
			want: []summary.Summary{
				{Path: "a.txt", Status: summary.StatusAdded, Uncommitted: true},
				{Path: "dir/one.txt", Status: summary.StatusUntracked, Uncommitted: true},
				{Path: "dir/two.txt", Status: summary.StatusUntracked, Uncommitted: true},
				{Path: "new file.txt", Status: summary.StatusUntracked, Uncommitted: true},
			},
		},
		{
			name:       "malformed records are skipped",
			status:     cli.Result{Stdout: nul("1 M", "2 R. short", "u UU short", "1 X"+statusEntry+"short.txt", "1 XM"+statusEntry+"x.txt")},
			nameStatus: nul("M", "x.txt"),
			want:       []summary.Summary{{Path: "x.txt", Status: summary.StatusModified, Uncommitted: true, Staged: true}},
		},
		{
			name:       "failing status leaves the files unmerged",
			status:     cli.Result{ExitCode: 128, Stderr: "fatal"},
			nameStatus: nul("M", "a.txt"),
			want:       []summary.Summary{{Path: "a.txt", Status: summary.StatusModified}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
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
			name:  "untracked text files have no outline",
			setup: func(repo *fake.Repo) { repo.Write("new.txt", "n\n") },
			want:  []scan.FileOutline{},
		},
		{
			name: "untracked binary files are marked",
			setup: func(repo *fake.Repo) {
				repo.Write("a.txt", "a\nb\n")
				repo.Write("new.txt", "n\n")
				repo.Write("dir/new.bin", "\x00\x01")
			},
			want: []scan.FileOutline{
				{Path: "a.txt", Hunks: []scan.HunkShape{{OldStart: 1, OldLines: 1, NewStart: 1, NewLines: 2}}},
				{Path: "dir/new.bin", Hunks: []scan.HunkShape{}, IsBinary: true},
			},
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

func TestPatchReadsOneFile(t *testing.T) {
	repo := fake.NewRepo(t)
	base := repo.Git("rev-parse", "HEAD")
	repo.Write("a.txt", "a\nb\n")
	repo.Write("other.txt", "x\n")
	repo.Git("add", "other.txt")
	patch, err := diff.New(diff.NewExecGit(repo)).Patch(repo.Dir(), base, "a.txt", "", 0)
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
	patch, err := diff.New(diff.NewExecGit(repo)).Patch(repo.Dir(), base, "*.txt", "", 0)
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
	patch, err := diff.New(diff.NewExecGit(repo)).Patch(repo.Dir(), base, tc.path, "", 0)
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
	patch, err := diff.New(diff.NewExecGit(repo)).Patch(repo.Dir(), base, "a.txt", "", 0)
	if err != nil || patch.Text != "" {
		t.Fatalf("patch = %+v, error %v, want an empty patch", patch, err)
	}
}

func TestPatchOfACommitLeavesNewFilesOut(t *testing.T) {
	repo := fake.NewRepo(t)
	base := repo.Git("rev-parse", "HEAD")
	repo.Write("new.txt", "n\n")
	patch, err := diff.New(diff.NewExecGit(repo)).Patch(repo.Dir(), base+"..HEAD", "new.txt", "", 0)
	if err != nil || patch.Text != "" {
		t.Fatalf("patch = %+v, error %v, want an empty patch", patch, err)
	}
}

type newFolderCase struct {
	name  string
	files int
	want  int
}

func (tc newFolderCase) run(t *testing.T) {
	repo := fake.NewRepo(t)
	for i := range tc.files {
		repo.Write(fmt.Sprintf("dir/%04d.txt", i), "n\n")
	}
	files, err := diff.New(diff.NewExecGit(repo)).Files(repo.Dir(), "HEAD")
	if err != nil {
		t.Fatalf("files: %v", err)
	}
	if len(files) != tc.want {
		t.Fatalf("%d entries, want %d", len(files), tc.want)
	}
}

func TestFilesListTheFilesOfANewFolder(t *testing.T) {
	cases := []newFolderCase{
		{name: "each file", files: 3, want: 3},
		{name: "a very large folder stays one entry", files: 1001, want: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestPatchRefusesAnEmptyPath(t *testing.T) {
	repo := fake.NewRepo(t)
	var invalid arg.InvalidError
	if _, err := diff.New(diff.NewExecGit(repo)).Patch(repo.Dir(), "HEAD", "", "", 0); !errors.As(err, &invalid) {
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
	patch, err := diff.New(git).Patch("/repo", "base", "a.txt", "", maxLines)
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
			want: hunk.Patch{Text: "diff --git a/a.txt b/a.txt\n@@ -1 +1 @@\n-a\n+b", Lines: 4, Whole: true},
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
	got, err := diff.New(diff.NewExecGit(repo)).Patch(repo.Dir(), base, "f.txt", "", tc.maxLines)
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
	patch, err := diff.New(diff.NewExecGit(repo)).Patch(repo.Dir(), base, "new.txt", "old.txt", 0)
	if err != nil {
		t.Fatalf("patch: %v", err)
	}
	for _, line := range []string{"rename from old.txt\n", "rename to new.txt\n", "-5\n+five\n"} {
		if !strings.Contains(patch.Text, line) {
			t.Fatalf("patch misses %q:\n%s", line, patch.Text)
		}
	}
}
