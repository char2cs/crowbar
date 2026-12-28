package wire_test

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	gitport "github.com/char2cs/crowbar/extensions/git/internal/wire/port"

	entry "github.com/char2cs/crowbar/extensions/git/internal/host/fs/entry"
	dep "github.com/char2cs/crowbar/extensions/git/internal/merge/dep"
	plan "github.com/char2cs/crowbar/extensions/git/internal/merge/plan"
	hunk "github.com/char2cs/crowbar/extensions/git/internal/search/hunk"
	source "github.com/char2cs/crowbar/extensions/git/internal/side/source"
	porcelain "github.com/char2cs/crowbar/extensions/git/internal/status/porcelain"

	"go.bytecodealliance.org/cm"

	witfs "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/fs"
	witprocess "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/process"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/diff"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/port"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
	"github.com/char2cs/crowbar/extensions/git/internal/host/fs"
	"github.com/char2cs/crowbar/extensions/git/internal/host/process"
	"github.com/char2cs/crowbar/extensions/git/internal/merge"
	"github.com/char2cs/crowbar/extensions/git/internal/search"
	"github.com/char2cs/crowbar/extensions/git/internal/side"
	"github.com/char2cs/crowbar/extensions/git/internal/status"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	fakefs "github.com/char2cs/crowbar/extensions/git/tests/fake/fs"
	fakeprocess "github.com/char2cs/crowbar/extensions/git/tests/fake/process"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/view"
)

type (
	runResult  = cm.Result[witprocess.ErrorShape, uint32, witprocess.Error]
	readResult = cm.Result[witprocess.ErrorShape, cm.Option[witprocess.Chunk], witprocess.Error]
	waitResult = cm.Result[witprocess.ErrorShape, int32, witprocess.Error]
	fsRead     = cm.Result[witfs.ErrorShape, cm.List[uint8], witfs.Error]
	fsStat     = cm.Result[witfs.EntryShape, witfs.Entry, witfs.Error]
	fsList     = cm.Result[witfs.ErrorShape, cm.List[witfs.Entry], witfs.Error]
	fsRemove   = cm.Result[witfs.Error, struct{}, witfs.Error]
)

type children struct {
	exec *fakeprocess.Exec
	live map[uint32]*fakeprocess.Child
	next uint32
}

func (c *children) run(cmd witprocess.Command) (result runResult) {
	env := make([]view.Pair, 0, cmd.Env.Len())
	for _, pair := range cmd.Env.Slice() {
		env = append(env, view.Pair{Key: pair[0], Value: pair[1]})
	}
	started, err := c.exec.Run(fakeprocess.Command{
		Template:  cmd.Template,
		Args:      cmd.Args.Slice(),
		Cwd:       cmd.CWD,
		Env:       env,
		Stdin:     cmd.Stdin.Value().Slice(),
		TimeoutMs: cmd.TimeoutMs.Some(),
	})
	if err != nil {
		return cm.Err[runResult](types.ErrorFailed(err.Error()))
	}
	c.next++
	c.live[c.next] = started
	return cm.OK[runResult](c.next)
}

func (c *children) read(handle uint32) readResult {
	chunk, found, _ := c.live[handle].Read()
	switch {
	case !found:
		return cm.OK[readResult](cm.None[witprocess.Chunk]())
	case chunk.Stderr:
		return cm.OK[readResult](cm.Some(witprocess.ChunkStderr(cm.ToList(chunk.Data))))
	}
	return cm.OK[readResult](cm.Some(witprocess.ChunkStdout(cm.ToList(chunk.Data))))
}

func (c *children) wait(handle uint32) waitResult {
	exit, _ := c.live[handle].Wait()
	return cm.OK[waitResult](exit)
}

func processOver(exec *fakeprocess.Exec) process.Imports {
	table := &children{exec: exec, live: map[uint32]*fakeprocess.Child{}}
	return process.Imports{
		Release: handover.Free,
		Run:     table.run,
		Read:    table.read,
		Wait:    table.wait,
		Kill:    func(handle uint32) { table.live[handle].Kill() },
		Drop:    func(uint32) {},
	}
}

func witEntry(item fakefs.Entry) witfs.Entry {
	return witfs.Entry{Name: item.Name, Dir: item.Dir, Size: item.Size, ModifiedMs: item.ModifiedMs}
}

func filesOver(origin *fakefs.Fs) fs.Imports {
	return fs.Imports{
		Release: handover.Free,
		Read: func(
			path string,
			offset uint64,
			length uint32,
		) fsRead {
			data, err := origin.Read(path, offset, length)
			if err != nil {
				return cm.Err[fsRead](types.ErrorNotFound(err.Error()))
			}
			return cm.OK[fsRead](cm.ToList(data))
		},
		List: func(path string) fsList {
			entries, err := origin.List(path)
			if err != nil {
				return cm.Err[fsList](types.ErrorNotFound(err.Error()))
			}
			listed := make([]witfs.Entry, 0, len(entries))
			for _, item := range entries {
				listed = append(listed, witEntry(item))
			}
			return cm.OK[fsList](cm.ToList(listed))
		},
		Stat: func(path string) fsStat {
			item, err := origin.Stat(path)
			if err != nil {
				return cm.Err[fsStat](types.ErrorNotFound(err.Error()))
			}
			return cm.OK[fsStat](witEntry(item))
		},
		Remove: func(
			path string,
			depth witfs.Depth,
		) fsRemove {
			if err := origin.Remove(path, fakefs.Depth(depth)); err != nil {
				return cm.Err[fsRemove](types.ErrorNotFound(err.Error()))
			}
			return cm.OK[fsRemove](struct{}{})
		},
	}
}

type world struct {
	host   *fake.Host
	runner cli.Runner
	files  entry.Files
}

func newWorld(repo *fake.Repo) world {
	host := fake.NewHost(repo.Dir())
	files := fs.New(filesOver(host.Fs))
	runner := cli.New(process.New(processOver(repo.Process())), host.Clock, files)
	return world{host: host, runner: runner, files: files}
}

type scriptedRunner struct {
	requests []cli.Request
	result   cli.Result
	failure  error
}

func (r *scriptedRunner) Run(req cli.Request) (
	result cli.Result,
	err error,
) {
	r.requests = append(r.requests, req)
	return r.result, r.failure
}

func TestRunPassesDirAndArgsToTheGitTemplate(t *testing.T) {
	runner := &scriptedRunner{result: cli.Result{Stdout: "out", Stderr: "err", ExitCode: 3}}
	got, err := wire.NewGit(runner).Run("/repo", "status", "--short")
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if got != runner.result {
		t.Fatalf("result = %+v, want %+v", got, runner.result)
	}
	if len(runner.requests) != 1 {
		t.Fatalf("requests = %d, want 1", len(runner.requests))
	}
	want := cli.Request{Template: cli.TemplateGit, Cwd: "/repo", Args: []string{"status", "--short"}}
	if !reflect.DeepEqual(runner.requests[0], want) {
		t.Fatalf("request = %+v, want %+v", runner.requests[0], want)
	}
}

func TestRunReturnsRunnerFailure(t *testing.T) {
	boom := errors.New("boom")
	_, err := wire.NewGit(&scriptedRunner{failure: boom}).Run("/repo", "status")
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v, want %v", err, boom)
	}
}

func gitOver(repo *fake.Repo) (
	git gitport.Shell,
	w world,
) {
	w = newWorld(repo)
	return wire.NewGit(w.runner), w
}

func TestStatusAndSideRunOverRealRepository(t *testing.T) {
	repo := fake.NewRepo(t)
	repo.Write("a.txt", "changed\n")
	repo.Write("b.txt", "new\n")
	git, w := gitOver(repo)
	if err := w.host.Fs.Write(repo.Dir()+"/b.txt", []byte("new\n")); err != nil {
		t.Fatal(err)
	}

	kinds := map[string]porcelain.Kind{}
	snap, err := status.New(git, &warnings{}).Read(repo.Dir(), "", "--ignored", func(listed porcelain.Entry) {
		kinds[listed.Path] = listed.Kind
	})
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	want := map[string]porcelain.Kind{"a.txt": porcelain.KindModified, "b.txt": porcelain.KindUntracked}
	if !maps.Equal(kinds, want) || snap.Branch != "main" {
		t.Fatalf("kinds = %v branch = %q, want %v on main", kinds, snap.Branch, want)
	}

	cases := []workingCase{
		{name: "through git", working: side.NewGitWorking(git)},
		{name: "through files", working: side.NewFileWorking(git, wire.NewFiles(w.files))},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run(repo.Dir()))
	}
}

type workingCase struct {
	name    string
	working source.Working
}

func (tc workingCase) run(dir string) func(t *testing.T) {
	return func(t *testing.T) {
		text, present, err := tc.working.Read(dir, "b.txt")
		read := present && text == "new\n"
		if err != nil || !read {
			t.Fatalf("side = %q present=%v err=%v", text, present, err)
		}
	}
}

func TestDiffRunsOverRealRepository(t *testing.T) {
	repo := fake.NewRepo(t)
	base := repo.Git("rev-parse", "HEAD")
	repo.Write("a.txt", "a\nmore\n")
	repo.Git("commit", "--quiet", "-am", "more")
	git, _ := gitOver(repo)
	reader := diff.New(git)

	page, err := reader.Page(repo.Dir(), base+"..HEAD", scan.Position{}, 10)
	if err != nil {
		t.Fatalf("files: %v", err)
	}
	want := []scan.ChangedFile{{
		Path: "a.txt", Status: scan.StatusModified, Additions: 1,
		Hunks: []scan.HunkShape{{OldStart: 1, OldLines: 1, NewStart: 1, NewLines: 2}},
	}}
	if !reflect.DeepEqual(page, scan.Page{Files: want}) {
		t.Fatalf("page = %+v, want %+v", page, want)
	}
	log, err := reader.Log(repo.Dir(), 10, 0)
	if err != nil || len(log) != 2 {
		t.Fatalf("log = %+v err=%v", log, err)
	}
}

func TestSearchRunsOverRealRepository(t *testing.T) {
	repo := fake.NewRepo(t)
	repo.Write("a.txt", "a\nAlpha beta\ngamma\n")
	git, _ := gitOver(repo)
	got, truncated, err := search.New(git).Search(repo.Dir(), "HEAD", "alpha", hunk.Options{})
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	want := []hunk.Hit{{Path: "a.txt", Side: hunk.SideNew, LineNumber: 2, Preview: "Alpha beta"}}
	if !slices.Equal(got, want) || truncated {
		t.Fatalf("hits = %+v truncated=%v, want %+v", got, truncated, want)
	}
}

type warnings struct {
	messages []string
}

func (w *warnings) Warn(message string) {
	w.messages = append(w.messages, message)
}

func TestMergeRunsOverRealRepository(t *testing.T) {
	repo := fake.NewRepo(t)
	git, w := gitOver(repo)
	child := filepath.Join(t.TempDir(), "child")
	repo.Git("worktree", "add", "-q", "-b", "feat", child)
	if err := os.WriteFile(filepath.Join(child, "c.txt"), []byte("c\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"add", "--", "c.txt"}, {"commit", "-q", "-m", "add c"}} {
		if result, err := git.Run(child, args...); err != nil || result.ExitCode != 0 {
			t.Fatalf("git %v: %+v %v", args, result, err)
		}
	}

	log := &warnings{}
	outcome, err := merge.New(git, wire.NewFiles(w.files), log).Merge(plan.Request{
		Strategy:    plan.StrategyMerge,
		ParentPath:  repo.Dir(),
		ChildPath:   child,
		ChildBranch: "feat",
	})
	if err != nil || outcome.ConflictsPending {
		t.Fatalf("merge: %+v %v", outcome, err)
	}
	if _, statErr := os.Stat(filepath.Join(repo.Dir(), "c.txt")); statErr != nil {
		t.Fatalf("merged file missing: %v", statErr)
	}
	if len(log.messages) != 0 {
		t.Fatalf("warnings = %v", log.messages)
	}
}

func TestOneRunnerSatisfiesEveryGitDependency(t *testing.T) {
	git := wire.NewGit(&scriptedRunner{})
	var (
		_ status.Git = git
		_ port.Git   = git
		_ source.Git = git
		_ search.Git = git
		_ dep.Git    = git
	)
}
