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
