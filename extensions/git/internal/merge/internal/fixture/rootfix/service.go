package rootfix

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/cli/file"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/process"
	"github.com/char2cs/crowbar/extensions/git/internal/merge"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/plan"
)

const (
	gitTemplate = "git"
	MainBranch  = "main"
	FeatBranch  = "feat"
	fileMode    = 0o600
	dirMode     = 0o750
	ScriptDir   = "/repo"
	scriptGit   = "/repo/.git/"
	MergeCmd    = "merge --no-ff --no-edit -- feat"
)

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

type diskFiles struct{}

func (diskFiles) Stat(path string) (
	entry file.Entry,
	err error,
) {
	_, err = os.Stat(path)
	return file.Entry{}, err
}

type RecordingLogger struct {
	messages []string
}

func (l *RecordingLogger) Warn(message string) {
	l.messages = append(l.messages, message)
}

type Fixture struct {
	T       *testing.T
	repo    *fake.Repo
	git     execGit
	Logger  *RecordingLogger
	Service *merge.Service
	Child   string
}

func NewFixture(t *testing.T) *Fixture {
	t.Helper()
	repo := fake.NewRepo(t)
	git := execGit{exec: repo.Process()}
	logger := &RecordingLogger{}
	child := filepath.Join(t.TempDir(), "child")
	repo.Git("worktree", "add", "-q", "-b", FeatBranch, child)
	return &Fixture{
		T:       t,
		repo:    repo,
		git:     git,
		Logger:  logger,
		Service: merge.New(git, diskFiles{}, logger),
		Child:   child,
	}
}

func (f *Fixture) Parent() string {
	return f.repo.Dir()
}

func (f *Fixture) In(
	dir string,
	args ...string,
) string {
	f.T.Helper()
	result, err := f.git.Run(dir, args...)
	if err != nil || result.ExitCode != 0 {
		f.T.Fatalf("git %s in %s: exit %d (%v): %s", strings.Join(args, " "), dir, result.ExitCode, err, result.Stderr)
	}
	return strings.TrimSpace(result.Stdout)
}

func (f *Fixture) Write(
	dir string,
	name string,
	content string,
) {
	f.T.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), dirMode); err != nil {
		f.T.Fatalf("create directory for %s: %v", name, err)
	}
	if err := os.WriteFile(path, []byte(content), fileMode); err != nil {
		f.T.Fatalf("write %s: %v", name, err)
	}
}

func (f *Fixture) Commit(
	dir string,
	name string,
	content string,
) {
	f.T.Helper()
	f.Write(dir, name, content)
	f.In(dir, "add", "--", name)
	f.In(dir, "commit", "-q", "-m", "change "+name)
}

func (f *Fixture) Exists(
	dir string,
	name string,
) bool {
	_, err := os.Stat(filepath.Join(dir, name))
	return err == nil
}

func (f *Fixture) RequireClean(dir string) {
	f.T.Helper()
	if status := f.In(dir, "status", "--porcelain"); status != "" {
		f.T.Fatalf("%s not clean: %q", dir, status)
	}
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

type Script struct {
	Merge          cli.Result
	Abort          cli.Result
	Marker         string
	Unmerged       bool
	UnmergedBefore bool
	Existing       []string
	Failures       map[string]error
}

type ScriptedGit struct {
	Script   Script
	present  map[string]bool
	Unmerged bool
	calls    []string
}

func NewScriptedGit(sc Script) (git *ScriptedGit) {
	git = &ScriptedGit{Script: sc, present: map[string]bool{}, Unmerged: sc.UnmergedBefore}
	for _, name := range sc.Existing {
		git.present[scriptGit+name] = true
	}
	return git
}

func (g *ScriptedGit) Run(
	_ string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	call := strings.Join(args, " ")
	g.calls = append(g.calls, call)
	if failure, found := g.Script.Failures[call]; found {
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

func (g *ScriptedGit) listUnmerged() cli.Result {
	if g.Unmerged {
		return cli.Result{Stdout: "100644 abc 1\ta.txt\n"}
	}
	return cli.Result{}
}

func (g *ScriptedGit) startMerge() cli.Result {
	if g.Script.Marker != "" {
		g.present[scriptGit+g.Script.Marker] = true
	}
	g.Unmerged = g.Unmerged || g.Script.Unmerged
	return g.Script.Merge
}

func (g *ScriptedGit) finishAbort() cli.Result {
	if g.Script.Abort.ExitCode == 0 {
		g.present = map[string]bool{}
	}
	return g.Script.Abort
}

func (g *ScriptedGit) Stat(path string) (
	entry file.Entry,
	err error,
) {
	if g.present[path] {
		return file.Entry{}, nil
	}
	return file.Entry{}, fs.ErrNotExist
}

type ScriptCase struct {
	Name      string
	Script    Script
	WantPend  bool
	WantErr   error
	WantMsg   string
	WantCalls []string
	WantWarn  string
}

func (tc ScriptCase) Run(t *testing.T) {
	git := NewScriptedGit(tc.Script)
	logger := &RecordingLogger{}
	service := merge.New(git, git, logger)
	outcome, err := service.Merge(plan.Request{
		Strategy:    plan.StrategyMerge,
		ParentPath:  ScriptDir,
		ChildBranch: FeatBranch,
	})
	requireFailure(t, err, tc)
	if outcome.ConflictsPending != tc.WantPend {
		t.Fatalf("conflicts pending = %v, want %v", outcome.ConflictsPending, tc.WantPend)
	}
	for _, call := range tc.WantCalls {
		if !slices.Contains(git.calls, call) {
			t.Fatalf("calls %v lack %q", git.calls, call)
		}
	}
	requireWarning(t, logger, tc.WantWarn)
}

func requireFailure(
	t *testing.T,
	err error,
	tc ScriptCase,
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
	t *testing.T,
	logger *RecordingLogger,
	want string,
) {
	t.Helper()
	if want == "" {
		if len(logger.messages) != 0 {
			t.Fatalf("unexpected warnings: %v", logger.messages)
		}
		return
	}
	if len(logger.messages) != 1 || !strings.Contains(logger.messages[0], want) {
		t.Fatalf("warnings = %v, want one containing %q", logger.messages, want)
	}
}
