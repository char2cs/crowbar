package status_test

import (
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/status"
	"github.com/char2cs/crowbar/extensions/git/internal/status/porcelain"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/gitport"
)

func TestMergeBase(t *testing.T) {
	repo := fake.NewRepo(t)
	fork := repo.Git("rev-parse", "HEAD")
	repo.Git("checkout", "--quiet", "-b", "feature")
	repo.Write("b.txt", "b\n")
	repo.Git("add", "b.txt")
	repo.Git("commit", "--quiet", "-m", "b")
	reader := status.New(status.NewExecGit(repo), &status.Notes{})

	got, err := reader.MergeBase(repo.Dir(), "main", "feature")
	if err != nil || got != fork {
		t.Fatalf("merge base = %q, %v; want %q", got, err, fork)
	}
	_, err = reader.MergeBase(repo.Dir(), "missing", "feature")
	var exit *cli.GitError
	if !errors.As(err, &exit) {
		t.Fatalf("err = %v, want ExitError", err)
	}
}

func TestMergeBasePropagatesSpawnFailures(t *testing.T) {
	failure := errors.New("spawn failed")
	_, err := status.New(status.NewFailingGit(failure), &status.Notes{}).MergeBase("/repo", "a", "b")
	if !errors.Is(err, failure) {
		t.Fatalf("err = %v", err)
	}
}

func TestRevParse(t *testing.T) {
	repo := fake.NewRepo(t)
	head := repo.Git("rev-parse", "HEAD")
	reader := status.New(status.NewExecGit(repo), &status.Notes{})

	got, err := reader.RevParse(repo.Dir(), "HEAD")
	if err != nil || got != head {
		t.Fatalf("rev-parse = %q, %v; want %q", got, err, head)
	}
	_, err = reader.RevParse(repo.Dir(), "missing")
	if !errors.Is(err, status.ErrRevisionNotFound) {
		t.Fatalf("err = %v, want ErrRevisionNotFound", err)
	}
}

func TestRevParsePropagatesSpawnFailures(t *testing.T) {
	failure := errors.New("spawn failed")
	_, err := status.New(status.NewFailingGit(failure), &status.Notes{}).RevParse("/repo", "HEAD")
	if !errors.Is(err, failure) {
		t.Fatalf("err = %v", err)
	}
}

type forkCase struct {
	name       string
	setup      func(repo *fake.Repo) (base string)
	wantFork   func(repo *fake.Repo) string
	wantCommit bool
}

func (tc forkCase) run(t *testing.T) {
	repo := fake.NewRepo(t)
	base := tc.setup(repo)
	point, err := status.New(status.NewExecGit(repo), &status.Notes{}).ForkPoint(repo.Dir(), base)
	if err != nil {
		t.Fatalf("fork point: %v", err)
	}
	want := porcelain.ForkPoint{Commit: tc.wantFork(repo), HasCommits: tc.wantCommit}
	if point != want {
		t.Fatalf("fork point = %+v, want %+v", point, want)
	}
}

func TestForkPoint(t *testing.T) {
	cases := []forkCase{
		{
			name: "branch name resolves to the merge base",
			setup: func(repo *fake.Repo) string {
				repo.Git("checkout", "--quiet", "-b", "feature")
				repo.Write("b.txt", "b\n")
				repo.Git("add", "b.txt")
				repo.Git("commit", "--quiet", "-m", "b")
				return "main"
			},
			wantFork:   func(repo *fake.Repo) string { return repo.Git("rev-parse", "main") },
			wantCommit: true,
		},
		{
			name: "no commits ahead of the base",
			setup: func(repo *fake.Repo) string {
				repo.Git("checkout", "--quiet", "-b", "feature")
				return "main"
			},
			wantFork: func(repo *fake.Repo) string { return repo.Git("rev-parse", "main") },
		},
		{
			name: "detached parent head given as a commit id",
			setup: func(repo *fake.Repo) string {
				parent := repo.Git("rev-parse", "HEAD")
				repo.Git("checkout", "--quiet", "-b", "feature")
				repo.Write("b.txt", "b\n")
				repo.Git("add", "b.txt")
				repo.Git("commit", "--quiet", "-m", "b")
				return parent
			},
			wantFork:   func(repo *fake.Repo) string { return repo.Git("rev-parse", "main") },
			wantCommit: true,
		},
		{
			name: "origin tracking ref with fewer commits ahead wins",
			setup: func(repo *fake.Repo) string {
				repo.Git("checkout", "--quiet", "-b", "feature")
				repo.Write("b.txt", "b\n")
				repo.Git("add", "b.txt")
				repo.Git("commit", "--quiet", "-m", "b")
				repo.Git("update-ref", "refs/remotes/origin/main", "HEAD")
				repo.Git("checkout", "--quiet", "main")
				repo.Write("c.txt", "c\n")
				repo.Git("add", "c.txt")
				repo.Git("commit", "--quiet", "-m", "c")
				repo.Git("checkout", "--quiet", "feature")
				return "main"
			},
			wantFork:   func(repo *fake.Repo) string { return repo.Git("rev-parse", "HEAD") },
			wantCommit: false,
		},
		{
			name:     "unknown base has no fork point",
			setup:    func(*fake.Repo) string { return "missing" },
			wantFork: func(*fake.Repo) string { return "" },

			wantCommit: true,
		},
		{
			name:       "empty base has no fork point",
			setup:      func(*fake.Repo) string { return "" },
			wantFork:   func(*fake.Repo) string { return "" },
			wantCommit: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type unbornCase struct {
	name string
	base string
}

func (tc unbornCase) run(t *testing.T) {
	reader := status.New(status.NewScriptedGit(map[string]cli.Result{
		revListHeadKey: {ExitCode: 128},
	}), &status.Notes{})
	point, err := reader.ForkPoint("/repo", tc.base)
	if err != nil {
		t.Fatalf("fork point: %v", err)
	}
	if point != (porcelain.ForkPoint{}) {
		t.Fatalf("fork point = %+v", point)
	}
}

func TestForkPointOfAnUnbornRepository(t *testing.T) {
	cases := []unbornCase{
		{name: "empty base", base: ""},
		{name: "named base", base: "main"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestForkPointSkipsACandidateWithoutMergeBase(t *testing.T) {
	reader := status.New(status.NewScriptedGit(map[string]cli.Result{
		originMainKey:          {Stdout: "1\n"},
		mainKey:                {Stdout: "2\n"},
		"merge-base main HEAD": {Stdout: forkCommit + "\n"},
	}), &status.Notes{})
	point, err := reader.ForkPoint("/repo", "main")
	if err != nil {
		t.Fatalf("fork point: %v", err)
	}
	if point.Commit != forkCommit || !point.HasCommits {
		t.Fatalf("fork point = %+v", point)
	}
}

func TestForkPointPropagatesSpawnFailures(t *testing.T) {
	failure := errors.New("spawn failed")
	for _, base := range []string{"", "main"} {
		_, err := status.New(status.NewFailingGit(failure), &status.Notes{}).ForkPoint("/repo", base)
		if !errors.Is(err, failure) {
			t.Fatalf("base %q: err = %v", base, err)
		}
	}
}

const revListHeadKey = "rev-list --count HEAD"

type conflictCase struct {
	name       string
	parentFile string
	base       string
	want       bool
	wantErr    bool
}

func (tc conflictCase) run(t *testing.T) {
	repo := fake.NewRepo(t)
	repo.Git("switch", "--quiet", "-c", "feature")
	commitFile(repo, "one")
	repo.Git("switch", "--quiet", "main")
	repo.Write(tc.parentFile, "parent\n")
	repo.Git("add", tc.parentFile)
	repo.Git("commit", "--quiet", "-m", "parent")
	repo.Git("switch", "--quiet", "feature")

	got, err := status.New(status.NewExecGit(repo), &status.Notes{}).Conflicts(repo.Dir(), tc.base)

	if (err != nil) != tc.wantErr || got != tc.want {
		t.Fatalf("conflicts = %v, %v; want %v, error %v", got, err, tc.want, tc.wantErr)
	}
}

func TestConflictsSaysWhetherTheBranchesMergeCleanly(t *testing.T) {
	cases := []conflictCase{
		{name: "both wrote the same file", parentFile: "one", base: "main", want: true},
		{name: "work in separate files", parentFile: "other", base: "main"},
		{name: "a parent git cannot read", parentFile: "one", base: "missing", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestConflictsPropagatesSpawnFailures(t *testing.T) {
	failure := errors.New("spawn failed")
	_, err := status.New(status.NewFailingGit(failure), &status.Notes{}).Conflicts("/repo", "main")
	if !errors.Is(err, failure) {
		t.Fatalf("err = %v", err)
	}
}

type unknownExitCase struct {
	name    string
	replies map[string]cli.Result
}

func (tc unknownExitCase) run(t *testing.T) {
	got, err := status.New(status.NewScriptedGit(tc.replies), &status.Notes{}).RebaseConflicts("/repo", "main")

	if err == nil || got {
		t.Fatalf("conflicts = %v, %v; want an error", got, err)
	}
}

func TestAMergeTreeThatCannotAnswerIsAnError(t *testing.T) {
	merging := "merge-tree --write-tree main HEAD"
	usage := cli.Result{ExitCode: 129, Stderr: "usage: git merge-tree"}
	cases := []unknownExitCase{
		{name: "while comparing", replies: map[string]cli.Result{merging: usage}},
		{name: "while replaying", replies: map[string]cli.Result{
			merging:                                  {ExitCode: 1, Stdout: "tree\n"},
			"cherry main HEAD":                       {Stdout: "- picked\n+ kept\n"},
			"rev-parse --verify --quiet main^{tree}": {Stdout: "onto\n"},
			"rev-list --parents main..HEAD":          {Stdout: "kept parent\n"},
			"hash-object -t commit -w --stdin":       {Stdout: "standin\n"},
			"merge-tree --write-tree standin kept":   usage,
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type joinedCase struct {
	name       string
	parentFile string
	want       bool
}

func (tc joinedCase) run(t *testing.T) {
	repo := fake.NewRepo(t)
	repo.Git("switch", "--quiet", "-c", "feature")
	commitFile(repo, "one")
	picked := repo.Git("rev-parse", "HEAD")
	repo.Git("switch", "--quiet", "--orphan", "side")
	commitFile(repo, "two")
	repo.Git("switch", "--quiet", "feature")
	repo.Git("merge", "--quiet", "--no-edit", "--allow-unrelated-histories", "side")
	repo.Git("switch", "--quiet", "main")
	repo.Git("commit", "--quiet", "--allow-empty", "-m", "elsewhere")
	repo.Git("cherry-pick", picked)
	committedInMain(repo, "one", "rewritten")
	committedInMain(repo, tc.parentFile, "rewritten")

	got, err := status.New(status.NewExecGit(repo), &status.Notes{}).RebaseConflicts(repo.Dir(), "main")

	if err != nil || got != tc.want {
		t.Fatalf("conflicts = %v, %v; want %v", got, err, tc.want)
	}
}

func TestARebaseReplaysARootCommitFromBesideAMerge(t *testing.T) {
	cases := []joinedCase{
		{name: "the parent wrote the same file", parentFile: "two", want: true},
		{name: "the parent worked elsewhere", parentFile: "three"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestARebaseIgnoresWhatTheParentAlreadyPicked(t *testing.T) {
	repo := fake.NewRepo(t)
	repo.Git("switch", "--quiet", "-c", "feature")
	commitFile(repo, "one")
	picked := repo.Git("rev-parse", "HEAD")
	repo.Git("switch", "--quiet", "main")
	repo.Git("commit", "--quiet", "--allow-empty", "-m", "elsewhere")
	repo.Git("cherry-pick", picked)
	committedInMain(repo, "one", "rewritten")
	reader := status.New(status.NewExecGit(repo), &status.Notes{})

	merging, mergeErr := reader.Conflicts(repo.Dir(), "main")
	rebasing, rebaseErr := reader.RebaseConflicts(repo.Dir(), "main")

	onlyTheMerge := merging && !rebasing
	failed := errors.Join(mergeErr, rebaseErr)
	if failed != nil || !onlyTheMerge {
		t.Fatalf("merging = %v %v, rebasing = %v %v", merging, mergeErr, rebasing, rebaseErr)
	}
	repo.Git("rebase", "--quiet", "main")
}

func TestARebaseStillClashesOnTheCommitsTheParentHasNotPicked(t *testing.T) {
	repo := fake.NewRepo(t)
	repo.Git("switch", "--quiet", "-c", "feature")
	commitFile(repo, "one")
	picked := repo.Git("rev-parse", "HEAD")
	commitFile(repo, "two")
	repo.Git("switch", "--quiet", "main")
	repo.Git("commit", "--quiet", "--allow-empty", "-m", "elsewhere")
	repo.Git("cherry-pick", picked)
	committedInMain(repo, "two", "rewritten")

	got, err := status.New(status.NewExecGit(repo), &status.Notes{}).RebaseConflicts(repo.Dir(), "main")

	if err != nil || !got {
		t.Fatalf("conflicts = %v, %v; want the second commit to clash", got, err)
	}
}

type anonymousGit struct {
	t    *testing.T
	home string
}

func (g anonymousGit) Run(
	dir string,
	args ...string,
) (
	cli.Result,
	error,
) {
	return g.Feed(dir, nil, args...)
}

func (g anonymousGit) Stream(
	dir string,
	out io.Writer,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	result, err = g.Run(dir, args...)
	return gitport.Replay(out, result, err)
}

func (g anonymousGit) Feed(
	dir string,
	input []byte,
	args ...string,
) (
	out cli.Result,
	err error,
) {
	var stdout, stderr strings.Builder
	cmd := exec.CommandContext(g.t.Context(), "git", args...)
	cmd.Dir, cmd.Stdout, cmd.Stderr, cmd.Stdin = dir, &stdout, &stderr, bytes.NewReader(input)
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + g.home, "GIT_CONFIG_NOSYSTEM=1"}
	var exited *exec.ExitError
	if err = cmd.Run(); err != nil && !errors.As(err, &exited) {
		return cli.Result{}, err
	}
	return cli.Result{Stdout: stdout.String(), Stderr: stderr.String(), ExitCode: cmd.ProcessState.ExitCode()}, nil
}

func TestARebaseIsReadWithoutAConfiguredIdentity(t *testing.T) {
	home := t.TempDir()
	config := []byte("[user]\n\tuseConfigOnly = true\n")
	if err := os.WriteFile(filepath.Join(home, ".gitconfig"), config, 0o600); err != nil {
		t.Fatal(err)
	}
	repo := fake.NewRepo(t)
	repo.Git("switch", "--quiet", "-c", "feature")
	commitFile(repo, "one")
	picked := repo.Git("rev-parse", "HEAD")
	commitFile(repo, "two")
	repo.Git("switch", "--quiet", "main")
	repo.Git("commit", "--quiet", "--allow-empty", "-m", "elsewhere")
	repo.Git("cherry-pick", picked)
	committedInMain(repo, "two", "rewritten")

	got, err := status.New(anonymousGit{t: t, home: home}, &status.Notes{}).RebaseConflicts(repo.Dir(), "main")

	if err != nil || !got {
		t.Fatalf("conflicts = %v, %v; want the second commit to clash", got, err)
	}
}

type oldGit struct {
	*status.ExecGit
	refusal  cli.Result
	versions *int
}

func (g oldGit) Run(
	dir string,
	args ...string,
) (
	cli.Result,
	error,
) {
	if args[0] == "version" {
		*g.versions++
		return cli.Result{Stdout: "git version 2.34.1\n"}, nil
	}
	if args[0] == "merge-tree" {
		return g.refusal, nil
	}
	return g.ExecGit.Run(dir, args...)
}

type oldGitCase struct {
	name    string
	refusal cli.Result
}

func (tc oldGitCase) run(t *testing.T) {
	repo := fake.NewRepo(t)
	repo.Git("switch", "--quiet", "-c", "feature")
	commitFile(repo, "one")
	tip := repo.Git("rev-parse", "HEAD")
	squashedIntoMain(repo)
	versions := 0
	reader := status.New(oldGit{ExecGit: status.NewExecGit(repo), refusal: tc.refusal, versions: &versions}, &status.Notes{})
	landing := status.Landing{Tip: tip, Parent: repo.Git("rev-parse", "main")}
	if err := reader.MarkMerged(repo.Dir(), "main", landing); err != nil {
		t.Fatal(err)
	}

	merging, mergeErr := reader.Conflicts(repo.Dir(), "main")
	rebasing, rebaseErr := reader.RebaseConflicts(repo.Dir(), "main")
	point, pointErr := reader.ForkPoint(repo.Dir(), "main")

	failed := errors.Join(mergeErr, rebaseErr, pointErr)
	clashed := merging || rebasing
	if failed != nil || clashed {
		t.Fatalf("conflicts = %v %v, error %v; want none", merging, rebasing, failed)
	}
	if point.Commit != tip || versions != 1 {
		t.Fatalf("fork point = %+v after %d version reads, want %s after 1", point, versions, tip)
	}
}

func TestAGitTooOldToWriteTreesAnswersAsBefore(t *testing.T) {
	cases := []oldGitCase{
		{name: "the option read as a tree", refusal: cli.Result{ExitCode: 128, Stderr: "fatal: unknown rev --write-tree"}},
		{name: "usage", refusal: cli.Result{ExitCode: 129, Stderr: "usage: git merge-tree"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
