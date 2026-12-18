package diff_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/diff"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/summary"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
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
				{Path: "dir/", Status: summary.StatusUntracked, Uncommitted: true},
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
