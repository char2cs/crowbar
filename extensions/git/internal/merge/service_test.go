package merge_test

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
)

const (
	gitTemplate = "git"
	mainBranch  = "main"
	featBranch  = "feat"
	fileMode    = 0o600
	dirMode     = 0o750
	scriptDir   = "/repo"
	scriptGit   = "/repo/.git/"
	mergeCmd    = "merge --no-ff --no-edit -- feat"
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

type recordingLogger struct {
	messages []string
}

func (l *recordingLogger) Warn(message string) {
	l.messages = append(l.messages, message)
}

type fixture struct {
	t       *testing.T
	repo    *fake.Repo
	git     execGit
	logger  *recordingLogger
	service *merge.Service
	child   string
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	repo := fake.NewRepo(t)
	git := execGit{exec: repo.Process()}
	logger := &recordingLogger{}
	child := filepath.Join(t.TempDir(), "child")
	repo.Git("worktree", "add", "-q", "-b", featBranch, child)
	return &fixture{
		t:       t,
		repo:    repo,
		git:     git,
		logger:  logger,
		service: merge.New(git, diskFiles{}, logger),
		child:   child,
	}
}

func (f *fixture) parent() string {
	return f.repo.Dir()
}

func (f *fixture) in(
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

func (f *fixture) write(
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

func (f *fixture) commit(
	dir string,
	name string,
	content string,
) {
	f.t.Helper()
	f.write(dir, name, content)
	f.in(dir, "add", "--", name)
	f.in(dir, "commit", "-q", "-m", "change "+name)
}

func (f *fixture) exists(
	dir string,
	name string,
) bool {
	_, err := os.Stat(filepath.Join(dir, name))
	return err == nil
}

func (f *fixture) requireClean(dir string) {
	f.t.Helper()
	if status := f.in(dir, "status", "--porcelain"); status != "" {
		f.t.Fatalf("%s not clean: %q", dir, status)
	}
}

func sameError(
	got error,
	want error,
) bool {
	if want == nil {
		return got == nil
	}
	return errors.Is(got, want)
}

type script struct {
	merge          cli.Result
	abort          cli.Result
	marker         string
	unmerged       bool
	unmergedBefore bool
	existing       []string
	failures       map[string]error
}

type scriptedGit struct {
	script   script
	present  map[string]bool
	unmerged bool
	calls    []string
}

func newScriptedGit(sc script) (git *scriptedGit) {
	git = &scriptedGit{script: sc, present: map[string]bool{}, unmerged: sc.unmergedBefore}
	for _, name := range sc.existing {
		git.present[scriptGit+name] = true
	}
	return git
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
	if failure, found := g.script.failures[call]; found {
		return cli.Result{}, failure
	}
	switch call {
	case "rev-parse --git-dir":
		return cli.Result{Stdout: ".git\n"}, nil
	case "rev-parse HEAD":
		return cli.Result{Stdout: "tip\n"}, nil
	case "ls-files --unmerged":
		return g.listUnmerged(), nil
	case mergeCmd:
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
	if g.script.marker != "" {
		g.present[scriptGit+g.script.marker] = true
	}
	g.unmerged = g.unmerged || g.script.unmerged
	return g.script.merge
}

func (g *scriptedGit) finishAbort() cli.Result {
	if g.script.abort.ExitCode == 0 {
		g.present = map[string]bool{}
	}
	return g.script.abort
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

type scriptCase struct {
	name      string
	script    script
	wantPend  bool
	wantErr   error
	wantMsg   string
	wantCalls []string
	wantWarn  string
}

func (tc scriptCase) run(t *testing.T) {
	git := newScriptedGit(tc.script)
	logger := &recordingLogger{}
	service := merge.New(git, git, logger)
	outcome, err := service.Merge(merge.Request{
		Strategy:    merge.StrategyMerge,
		ParentPath:  scriptDir,
		ChildBranch: featBranch,
	})
	requireFailure(t, err, tc)
	if outcome.ConflictsPending != tc.wantPend {
		t.Fatalf("conflicts pending = %v, want %v", outcome.ConflictsPending, tc.wantPend)
	}
	for _, call := range tc.wantCalls {
		if !slices.Contains(git.calls, call) {
			t.Fatalf("calls %v lack %q", git.calls, call)
		}
	}
	requireWarning(t, logger, tc.wantWarn)
}

func requireFailure(
	t *testing.T,
	err error,
	tc scriptCase,
) {
	t.Helper()
	if tc.wantMsg == "" {
		if !sameError(err, tc.wantErr) {
			t.Fatalf("err = %v, want %v", err, tc.wantErr)
		}
		return
	}
	if !strings.Contains(fmt.Sprint(err), tc.wantMsg) {
		t.Fatalf("err = %v, want it to contain %q", err, tc.wantMsg)
	}
}

func requireWarning(
	t *testing.T,
	logger *recordingLogger,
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

func TestServiceSurfacesGitFailures(t *testing.T) {
	failure := errors.New("process gone")
	git := newScriptedGit(script{failures: map[string]error{"add -- a.txt": failure}})
	service := merge.New(git, git, &recordingLogger{})
	err := service.Commit(merge.CommitRequest{Dir: scriptDir, Chosen: []string{"a.txt"}, Subject: "s"})
	if !errors.Is(err, failure) {
		t.Fatalf("err = %v, want it to wrap %v", err, failure)
	}
}
