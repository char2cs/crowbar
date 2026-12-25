package worktree_test

import (
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/port"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/process"
)

const (
	gitTemplate    = "git"
	mainBranch     = "main"
	featBranch     = "feat"
	gitFailureExit = 128
)

type processRunner struct {
	exec *process.Exec
}

func (r processRunner) Run(req port.Request) (
	result port.Result,
	err error,
) {
	child, err := r.exec.Run(process.Command{Template: gitTemplate, Args: req.Args, Cwd: req.Cwd})
	if err != nil {
		return port.Result{}, err
	}
	stdout, stderr := child.Output()
	exit, err := child.Wait()
	return port.Result{Stdout: string(stdout), Stderr: string(stderr), ExitCode: int(exit)}, err
}

type scriptedRunner struct {
	reply    func(req port.Request) port.Result
	failure  error
	requests []port.Request
}

func (r *scriptedRunner) Run(req port.Request) (
	result port.Result,
	err error,
) {
	r.requests = append(r.requests, req)
	if r.failure != nil {
		return port.Result{}, r.failure
	}
	return r.reply(req), nil
}

func (r *scriptedRunner) subcommands() (commands []string) {
	for _, req := range r.requests {
		commands = append(commands, strings.Join(req.Args, " "))
	}
	return commands
}

type recorder struct {
	messages []string
}

func (r *recorder) Warn(message string) {
	r.messages = append(r.messages, message)
}

func (r *recorder) mentions(fragment string) bool {
	for _, message := range r.messages {
		if strings.Contains(message, fragment) {
			return true
		}
	}
	return false
}

type rig struct {
	t       *testing.T
	repo    *fake.Repo
	origin  string
	root    string
	log     *recorder
	service *worktree.Service
	owned   []string
}

func newRig(t *testing.T) (
	r *rig,
) {
	t.Helper()
	repo := fake.NewRepo(t)
	log := &recorder{}
	root := t.TempDir()
	r = &rig{t: t, repo: repo, root: root, log: log}
	r.service = worktree.New(processRunner{exec: repo.Process()}, log, rootsOf(root), r, fake.DiskPaths{})
	return r
}

func (r *rig) Created() (
	paths []string,
	err error,
) {
	return r.owned, nil
}

func (r *rig) Stored(string) (
	paths []string,
	err error,
) {
	return r.owned, nil
}

func newRigWithOrigin(t *testing.T) *rig {
	t.Helper()
	r := newRig(t)
	r.origin = filepath.Join(t.TempDir(), "origin.git")
	r.repo.Git("clone", "--quiet", "--bare", r.repo.Dir(), r.origin)
	r.repo.Git("remote", "add", "origin", r.origin)
	r.repo.Git("fetch", "--quiet", "origin")
	return r
}

func (r *rig) git(args ...string) string {
	r.t.Helper()
	return r.repo.Git(args...)
}

func (r *rig) commit(message string) {
	r.t.Helper()
	r.git("commit", "--quiet", "--allow-empty", "-m", message)
}

func (r *rig) pushFeature() {
	r.t.Helper()
	r.git("checkout", "--quiet", "-b", featBranch)
	r.commit("remote work")
	r.git("push", "--quiet", "origin", featBranch)
	r.git("checkout", "--quiet", mainBranch)
}

func (r *rig) path(name string) string {
	return filepath.Join(r.root, name)
}

func (r *rig) branchOf(dir string) string {
	r.t.Helper()
	return r.git("-C", dir, "rev-parse", "--abbrev-ref", "HEAD")
}

func (r *rig) config(key string) string {
	r.t.Helper()
	return r.git("config", "--get", key)
}

func requireNoError(
	t *testing.T,
	err error,
) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func requireEqual[T any](
	t *testing.T,
	got T,
	want T,
) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func requireAs[T error](
	t *testing.T,
	err error,
) (target T) {
	t.Helper()
	if !errors.As(err, &target) {
		t.Fatalf("err = %v, want %T", err, target)
	}
	return target
}

func requireKind[T error](
	t *testing.T,
	err error,
) {
	t.Helper()
	var target T
	if !errors.As(err, &target) {
		t.Fatalf("err = %v, want %T", err, target)
	}
}

func requireErrorContains(
	t *testing.T,
	err error,
	fragment string,
) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), fragment) {
		t.Fatalf("err = %v, want it to contain %q", err, fragment)
	}
}

func okReply(stdout string) port.Result {
	return port.Result{Stdout: stdout}
}

func failReply(stderr string) port.Result {
	return port.Result{Stderr: stderr, ExitCode: gitFailureExit}
}

func TestRunnerFailureIsWrappedWithTheOperation(t *testing.T) {
	boom := errors.New("host down")
	runner := &scriptedRunner{failure: boom}
	service := worktree.New(runner, &recorder{}, noRoots, fake.OwnedWorktrees(), fake.DiskPaths{})
	err := service.Prune("/repo")
	requireEqual(t, errors.Is(err, boom), true)
	requireErrorContains(t, err, "worktree: worktree prune")
}

type revParseCase struct {
	name      string
	start     string
	wantFound bool
}

func (c revParseCase) run(t *testing.T) {
	r := newRig(t)
	_, err := r.service.AddBranch(r.repo.Dir(), r.path("wt"), featBranch, c.start)
	if c.wantFound {
		requireNoError(t, err)
		return
	}
	requireErrorContains(t, err, "resolve start: branch not found: "+c.start)
}

func TestStartRevisionIsResolvedBeforeTheAdd(t *testing.T) {
	cases := []revParseCase{
		{name: "a branch name", start: mainBranch, wantFound: true},
		{name: "HEAD", start: "HEAD", wantFound: true},
		{name: "an unknown ref", start: "nope"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type rootsCase struct {
	name      string
	roots     []string
	path      string
	wantOwned bool
}

func (c rootsCase) run(t *testing.T) {
	runner := &scriptedRunner{reply: func(port.Request) port.Result {
		return okReply("")
	}}
	worktree.New(runner, &recorder{}, rootsOf(c.roots...), fake.OwnedWorktrees(), fake.DiskPaths{}).Remove("/repo", c.path)
	requireEqual(t, len(runner.requests) == 1, c.wantOwned)
}

func TestRootsDecideWhichWorktreesAreCrowbarsOwn(t *testing.T) {
	cases := []rootsCase{
		{name: "under a root", roots: []string{"/h/projects"}, path: "/h/projects/a/b", wantOwned: true},
		{name: "under the second root", roots: []string{"/h/projects", "/h/git"}, path: "/h/git/feat.2", wantOwned: true},
		{name: "root given with a trailing slash", roots: []string{"/h/projects/"}, path: "/h/projects/a", wantOwned: true},
		{name: "path needs cleaning", roots: []string{"/h/projects"}, path: "/h/projects/x/../a", wantOwned: true},
		{name: "the root itself", roots: []string{"/h/projects"}, path: "/h/projects"},
		{name: "a sibling sharing the prefix", roots: []string{"/h/projects"}, path: "/h/projects2/a"},
		{name: "dot-dot escapes the root", roots: []string{"/h/projects"}, path: "/h/projects/../elsewhere"},
		{name: "no roots", path: "/h/projects/a"},
		{name: "empty path", roots: []string{"/h/projects"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func noRoots() []string {
	return nil
}

func rootsOf(roots ...string) port.Roots {
	return func() []string {
		return roots
	}
}
