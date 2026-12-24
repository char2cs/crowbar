package commit_test

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/commit"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/kind"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/refuse"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/repo"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/run"
	save "github.com/char2cs/crowbar/extensions/git/internal/merge/save"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/process"
	"github.com/char2cs/crowbar/extensions/git/tests/integration"
)

type commitCase struct {
	name    string
	key     string
	setup   func(*integration.World)
	refusal string
	failure error
}

func (tc commitCase) run(t *testing.T) {
	w := integration.NewWorld()
	w.Script("/w/a", "M\x00a.txt\x00M\x00b.txt\x00", "diff", "--cached", "--name-status", "-M", "-z")
	if tc.setup != nil {
		tc.setup(w)
	}
	req := commit.Request{
		Space:   integration.Space,
		Key:     tc.key,
		Chosen:  []string{"a.txt"},
		Skipped: []string{"b.txt"},
		Subject: "subject",
		Body:    "body",
	}
	err := newCommitter(w).Commit(req)
	switch {
	case tc.refusal != "":
		if !integration.RefusedWith(err, tc.refusal) {
			t.Fatalf("err = %v, want refusal %q", err, tc.refusal)
		}
		requireNoCommit(t, w)
	case tc.failure != nil:
		if !errors.Is(err, tc.failure) {
			t.Fatalf("err = %v, want %v", err, tc.failure)
		}
	default:
		requireCommitted(t, w, err)
	}
}

func requireNoCommit(
	t *testing.T,
	w *integration.World,
) {
	t.Helper()
	if len(w.Commits()) != 0 {
		t.Fatalf("commits = %+v, want none", w.Commits())
	}
}

func requireCommitted(
	t *testing.T,
	w *integration.World,
	err error,
) {
	t.Helper()
	if err != nil {
		t.Fatalf("commit: %v", err)
	}
	if len(w.Commits()) != 1 {
		t.Fatalf("commits = %+v, want one", w.Commits())
	}
	want := save.CommitRequest{
		Dir:     "/w/a",
		Chosen:  []string{":(top,literal)a.txt"},
		Staged:  []string{":(top,literal)b.txt"},
		Subject: "subject",
		Body:    "body",
	}
	if !reflect.DeepEqual(w.Commits()[0], want) {
		t.Fatalf("commit = %+v, want %+v", w.Commits()[0], want)
	}
}

func TestCommit(t *testing.T) {
	cases := []commitCase{
		{name: "stages the chosen files and commits in the worktree", key: integration.AKey},
		{
			name:    "a locked worktree conflicts",
			key:     integration.AKey,
			failure: refuse.LockedError{Reason: "workspace locked"},
			setup: func(w *integration.World) {
				w.Edit(integration.AKey, func(f *kind.Folder) { f.Locked = true })
			},
		},
		{name: "an unknown row refuses", key: "wt:none", refusal: "This row has no branch of its own."},
		{name: "a placeholder has no checkout to commit in", key: integration.HolderKey, refusal: "This row has no branch of its own."},
		{name: "a failed commit is reported", key: integration.AKey, failure: integration.ErrBoom, setup: func(w *integration.World) {
			w.Fail("commit", integration.ErrBoom)
		}},
		{name: "folders that cannot be listed", key: integration.AKey, failure: integration.ErrBoom, setup: func(w *integration.World) {
			w.Fail("list", integration.ErrBoom)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type repoGit struct {
	exec *process.Exec
}

func (g repoGit) Run(
	dir string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	child, err := g.exec.Run(process.Command{Template: "git", Args: args, Cwd: dir})
	if err != nil {
		return cli.Result{}, err
	}
	stdout, stderr := child.Output()
	exit, err := child.Wait()
	return cli.Result{Stdout: string(stdout), Stderr: string(stderr), ExitCode: int(exit)}, err
}

func (g repoGit) Require(
	op string,
	dir string,
	args ...string,
) error {
	result, err := g.Run(dir, args...)
	if err != nil {
		return err
	}
	return cli.RequireSuccess(op, result)
}

type realSaving struct {
	repo.Merging
	saver save.Committer
}

func (s realSaving) Commit(req save.CommitRequest) error {
	return s.saver.Commit(req)
}

type selectionCase struct {
	name    string
	setup   func(*fake.Repo)
	chosen  []string
	skipped []string
	refusal string
	want    []string
}

func (tc selectionCase) run(t *testing.T) {
	checkout := fake.NewRepo(t)
	checkout.Write("b.txt", "1\n2\n3\n4\n5\n")
	checkout.Git("add", "b.txt")
	checkout.Git("commit", "--quiet", "-m", "b")
	tc.setup(checkout)
	git := repoGit{exec: checkout.Process()}
	world := integration.NewWorld()
	world.Edit(integration.AKey, func(f *kind.Folder) { f.Path = checkout.Dir() })
	deps := world.Deps()
	deps.Git = git
	deps.Merging = realSaving{Merging: world, saver: save.New(git)}
	err := commit.New(run.New(deps)).Commit(commit.Request{
		Space:   integration.Space,
		Key:     integration.AKey,
		Chosen:  tc.chosen,
		Skipped: tc.skipped,
		Subject: "chosen",
	})
	if tc.refusal != "" {
		requireRefused(t, err, tc.refusal)
		return
	}
	if err != nil {
		t.Fatalf("commit: %v", err)
	}
	listed := checkout.Git("show", "--no-renames", "--name-status", "--format=", "HEAD")
	got := strings.Split(strings.ReplaceAll(listed, "\t", " "), "\n")
	slices.Sort(got)
	if !slices.Equal(got, tc.want) {
		t.Fatalf("committed %q, want %q", got, tc.want)
	}
}

func requireRefused(
	t *testing.T,
	err error,
	refusal string,
) {
	t.Helper()
	if !integration.RefusedWith(err, refusal) {
		t.Fatalf("err = %v, want refusal %q", err, refusal)
	}
}

func mergeInProgress(r *fake.Repo) {
	r.Git("checkout", "--quiet", "-b", "other")
	r.Write("b.txt", "from other\n")
	r.Git("commit", "--quiet", "-am", "other")
	r.Git("checkout", "--quiet", "main")
	r.Git("merge", "--quiet", "--no-ff", "--no-commit", "other")
	r.Write("mine.txt", "mine\n")
}

func TestCommitTakesExactlyTheChosenFiles(t *testing.T) {
	edit := func(r *fake.Repo) { r.Write("a.txt", "edited\n") }
	cases := []selectionCase{
		{
			name:    "a staged file that was not chosen stays out",
			setup:   func(r *fake.Repo) { edit(r); r.Write("c.txt", "c\n"); r.Git("add", "c.txt") },
			chosen:  []string{"a.txt"},
			skipped: []string{"c.txt"},
			want:    []string{"M a.txt"},
		},
		{
			name:   "a staged deletion",
			setup:  func(r *fake.Repo) { r.Git("rm", "--quiet", "b.txt") },
			chosen: []string{"b.txt"},
			want:   []string{"D b.txt"},
		},
		{
			name:    "a staged deletion that was not chosen stays out",
			setup:   func(r *fake.Repo) { edit(r); r.Git("rm", "--quiet", "b.txt") },
			chosen:  []string{"a.txt"},
			skipped: []string{"b.txt"},
			want:    []string{"M a.txt"},
		},
		{
			name:   "a file written again after its staged deletion",
			setup:  func(r *fake.Repo) { r.Git("rm", "--quiet", "b.txt"); r.Write("b.txt", "again\n") },
			chosen: []string{"b.txt"},
			want:   []string{"M b.txt"},
		},
		{
			name:   "a chosen rename takes its old name along",
			setup:  func(r *fake.Repo) { r.Git("mv", "b.txt", "moved.txt") },
			chosen: []string{"moved.txt"},
			want:   []string{"A moved.txt", "D b.txt"},
		},
		{
			name:    "a rename that was not chosen stays out whole",
			setup:   func(r *fake.Repo) { edit(r); r.Git("mv", "b.txt", "moved.txt") },
			chosen:  []string{"a.txt"},
			skipped: []string{"moved.txt"},
			want:    []string{"M a.txt"},
		},
		{
			name:   "a staged change nobody was offered stays staged",
			setup:  func(r *fake.Repo) { edit(r); r.Git("rm", "--quiet", "b.txt") },
			chosen: []string{"a.txt"},
			want:   []string{"D b.txt", "M a.txt"},
		},
		{
			name: "names that look like patterns are taken literally",
			setup: func(r *fake.Repo) {
				r.Write("[id].txt", "pattern\n")
				r.Write("d.txt", "plain\n")
				r.Git("add", ".")
			},
			chosen:  []string{"d.txt"},
			skipped: []string{"[id].txt"},
			want:    []string{"A d.txt"},
		},
		{
			name: "the other way round",
			setup: func(r *fake.Repo) {
				r.Write("[id].txt", "pattern\n")
				r.Write("d.txt", "plain\n")
				r.Git("add", ".")
			},
			chosen:  []string{"[id].txt"},
			skipped: []string{"d.txt"},
			want:    []string{"A [id].txt"},
		},
		{
			name:    "a merge in progress is not committed in part",
			setup:   mergeInProgress,
			chosen:  []string{"mine.txt"},
			skipped: []string{"b.txt"},
			refusal: "A merge is in progress — commit all of its files together.",
		},
		{
			name:   "a merge in progress is committed whole",
			setup:  mergeInProgress,
			chosen: []string{"b.txt", "mine.txt"},
			want:   []string{"AA mine.txt"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
