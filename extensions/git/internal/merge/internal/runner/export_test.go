package runner_test

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/cli/file"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/process"
	"github.com/char2cs/crowbar/extensions/git/internal/merge"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/dep"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/plan"
)

type diskFiles func(path string) (
	entry file.Entry,
	err error,
)

func (f diskFiles) Stat(path string) (
	entry file.Entry,
	err error,
) {
	return f(path)
}

func osStat(path string) (
	entry file.Entry,
	err error,
) {
	_, err = os.Stat(path)
	return file.Entry{}, err
}

const gitTemplate = "git"

type execGit struct {
	exec *process.Exec
}

func (g execGit) Run(
	dir string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	child, err := g.exec.Run(process.Command{Template: gitTemplate, Args: args, Cwd: dir})
	if err != nil {
		return cli.Result{}, err
	}
	stdout, stderr := child.Output()
	exit, err := child.Wait()
	return cli.Result{Stdout: string(stdout), Stderr: string(stderr), ExitCode: int(exit)}, err
}

const (
	MainBranch    = "main"
	FeatBranch    = "feat"
	SquashSubject = "Squash merge feat"
	fileMode      = 0o600
	dirMode       = 0o750
)

type Fixture interface {
	Layout
	Wires
	Edit
	Look
}

func NewFixture(
	t Reporter,
	repo *fake.Repo,
) Fixture {
	t.Helper()
	git := execGit{exec: repo.Process()}
	child := filepath.Join(t.TempDir(), "child")
	repo.Git("worktree", "add", "-q", "-b", FeatBranch, child)
	return &fixtureImpl{
		t:       t,
		repo:    repo,
		git:     git,
		service: merge.New(git, diskFiles(osStat), NewRecorder()),
		child:   child,
	}
}

type fixtureImpl struct {
	t       Reporter
	repo    *fake.Repo
	git     execGit
	service merge.Service
	child   string
}

func (f *fixtureImpl) Parent() string {
	return f.repo.Dir()
}

func (f *fixtureImpl) Child() string {
	return f.child
}

func (f *fixtureImpl) TempDir() string {
	return f.t.TempDir()
}

func (f *fixtureImpl) Git() dep.Git {
	return f.git
}

func (f *fixtureImpl) Files() dep.Files {
	return diskFiles(osStat)
}

func (f *fixtureImpl) Service() merge.Service {
	return f.service
}

func (f *fixtureImpl) In(
	dir string,
	args ...string,
) string {
	f.t.Helper()
	result, err := f.git.Run(dir, args...)
	if err != nil || result.ExitCode != 0 {
		f.t.Fatalf("git %s in %s: exit %d (%v): %s", strings.Join(args, " "), dir, result.ExitCode, err, result.Stderr)
	}
	return strings.TrimSpace(result.Stdout)
}

func (f *fixtureImpl) Write(
	dir string,
	name string,
	content string,
) {
	f.t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), dirMode); err != nil {
		f.t.Fatalf("create directory for %s: %v", name, err)
	}
	if err := os.WriteFile(path, []byte(content), fileMode); err != nil {
		f.t.Fatalf("write %s: %v", name, err)
	}
}

func (f *fixtureImpl) Commit(
	dir string,
	name string,
	content string,
) {
	f.t.Helper()
	f.Write(dir, name, content)
	f.In(dir, "add", "--", name)
	f.In(dir, "commit", "-q", "-m", "change "+name)
}

func (f *fixtureImpl) Exists(
	dir string,
	name string,
) bool {
	_, err := os.Stat(filepath.Join(dir, name))
	return err == nil
}

func (f *fixtureImpl) RequireClean(dir string) {
	f.t.Helper()
	if status := f.In(dir, "status", "--porcelain"); status != "" {
		f.t.Fatalf("%s not clean: %q", dir, status)
	}
}

type Case struct {
	Name      string
	Script    Script
	WantPend  bool
	WantErr   error
	WantMsg   string
	WantCalls []string
	WantWarn  string
}

func (tc Case) Run(t Reporter) {
	git := NewScript(tc.Script)
	warnings := NewRecorder()
	service := merge.New(git, git, warnings)
	outcome, err := service.Merge(plan.Request{
		Strategy:    plan.StrategyMerge,
		ParentPath:  Dir,
		ChildBranch: FeatBranch,
	})
	requireFailure(t, err, tc)
	if outcome.ConflictsPending != tc.WantPend {
		t.Fatalf("conflicts pending = %v, want %v", outcome.ConflictsPending, tc.WantPend)
	}
	for _, call := range tc.WantCalls {
		if !slices.Contains(git.Calls(), call) {
			t.Fatalf("calls %v lack %q", git.Calls(), call)
		}
	}
	requireWarning(t, warnings, tc.WantWarn)
}

func requireFailure(
	t Reporter,
	err error,
	tc Case,
) {
	t.Helper()
	if tc.WantMsg == "" {
		if !SameError(err, tc.WantErr) {
			t.Fatalf("err = %v, want %v", err, tc.WantErr)
		}
		return
	}
	if !strings.Contains(fmt.Sprint(err), tc.WantMsg) {
		t.Fatalf("err = %v, want it to contain %q", err, tc.WantMsg)
	}
}

func requireWarning(
	t Reporter,
	warnings Recorder,
	want string,
) {
	t.Helper()
	got := warnings.Messages()
	if want == "" {
		if len(got) != 0 {
			t.Fatalf("unexpected warnings: %v", got)
		}
		return
	}
	if len(got) != 1 || !strings.Contains(got[0], want) {
		t.Fatalf("warnings = %v, want one containing %q", got, want)
	}
}

const (
	Dir       = "/repo"
	scriptGit = "/repo/.git/"
	MergeCmd  = "merge --no-ff --no-edit -- feat"
)

type Git interface {
	Run(
		dir string,
		args ...string,
	) (
		result cli.Result,
		err error,
	)
	Stat(path string) (
		entry file.Entry,
		err error,
	)
	Calls() []string
}

func NewScript(sc Script) (git Git) {
	scripted := &scriptedGit{script: sc, present: map[string]bool{}, unmerged: sc.UnmergedBefore}
	for _, name := range sc.Existing {
		scripted.present[scriptGit+name] = true
	}
	git = scripted
	return git
}

func Boom() cli.Result {
	return cli.Result{ExitCode: 1, Stderr: "fatal: boom"}
}

func CannotAbort() cli.Result {
	return cli.Result{ExitCode: 128, Stderr: "cannot abort"}
}

type Script struct {
	Merge          cli.Result
	Abort          cli.Result
	Marker         string
	Unmerged       bool
	UnmergedBefore bool
	Existing       []string
	Failures       map[string]error
}

type scriptedGit struct {
	script   Script
	present  map[string]bool
	unmerged bool
	calls    []string
}

func (g *scriptedGit) Calls() []string {
	return g.calls
}

func (g *scriptedGit) Run(
	_ string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	call := strings.Join(args, " ")
	g.calls = append(g.calls, call)
	if failure, found := g.script.Failures[call]; found {
		return cli.Result{}, failure
	}
	switch call {
	case "rev-parse --git-dir":
		return cli.Result{Stdout: ".git\n"}, nil
	case "rev-parse HEAD":
		return cli.Result{Stdout: "tip\n"}, nil
	case "ls-files --unmerged":
		return g.listUnmerged(), nil
	case MergeCmd:
		return g.startMerge(), nil
	case "merge --abort", "rebase --abort", "reset --merge":
		return g.finishAbort(), nil
	}
	return cli.Result{}, nil
}

func (g *scriptedGit) listUnmerged() cli.Result {
	if g.unmerged {
		return cli.Result{Stdout: "100644 abc 1\ta.txt\n"}
	}
	return cli.Result{}
}

func (g *scriptedGit) startMerge() cli.Result {
	if g.script.Marker != "" {
		g.present[scriptGit+g.script.Marker] = true
	}
	g.unmerged = g.unmerged || g.script.Unmerged
	return g.script.Merge
}

func (g *scriptedGit) finishAbort() cli.Result {
	if g.script.Abort.ExitCode == 0 {
		g.present = map[string]bool{}
	}
	return g.script.Abort
}

func (g *scriptedGit) Stat(path string) (
	entry file.Entry,
	err error,
) {
	if g.present[path] {
		return file.Entry{}, nil
	}
	return file.Entry{}, fs.ErrNotExist
}

type Edit interface {
	In(
		dir string,
		args ...string,
	) string
	Write(
		dir string,
		name string,
		content string,
	)
	Commit(
		dir string,
		name string,
		content string,
	)
}

type Layout interface {
	Parent() string
	Child() string
	TempDir() string
}

type Look interface {
	Exists(
		dir string,
		name string,
	) bool
	RequireClean(dir string)
}

type Wires interface {
	Service() merge.Service
	Git() dep.Git
	Files() dep.Files
}

type Reporter interface {
	Helper()
	TempDir() string
	Fatalf(
		format string,
		args ...any,
	)
}

func SameError(
	got error,
	want error,
) bool {
	if want == nil {
		return got == nil
	}
	return errors.Is(got, want)
}

type buffer struct {
	messages []string
}

func (l *buffer) Warn(message string) {
	l.messages = append(l.messages, message)
}

func (l *buffer) Messages() []string {
	return l.messages
}

func NewRecorder() Recorder {
	return &buffer{}
}

type Recorder interface {
	Warn(message string)
	Messages() []string
}
