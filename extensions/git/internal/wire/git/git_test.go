package git_test

import (
	"errors"
	"maps"
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/diff"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/merge"
	"github.com/char2cs/crowbar/extensions/git/internal/search"
	"github.com/char2cs/crowbar/extensions/git/internal/side"
	"github.com/char2cs/crowbar/extensions/git/internal/status"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/git"
)

type fakeChild struct {
	child *fake.Child
}

func (c fakeChild) Read() (
	chunk cli.Chunk,
	found bool,
	err error,
) {
	read, found, err := c.child.Read()
	return cli.Chunk{Stderr: read.Stderr, Data: read.Data}, found, err
}

func (c fakeChild) Wait() (
	exit int32,
	err error,
) {
	return c.child.Wait()
}

func (c fakeChild) Kill() {
	c.child.Kill()
}

type fakeProcess struct {
	exec *fake.Exec
}

func (p fakeProcess) Run(cmd cli.Command) (
	child cli.Child,
	err error,
) {
	env := make([]fake.Pair, 0, len(cmd.Env))
	for _, pair := range cmd.Env {
		env = append(env, fake.Pair{Key: pair.Key, Value: pair.Value})
	}
	started, err := p.exec.Run(fake.Command{Template: cmd.Template, Args: cmd.Args, Cwd: cmd.Cwd, Env: env, Stdin: cmd.Stdin})
	if err != nil {
		return nil, err
	}
	return fakeChild{child: started}, nil
}

type fakeFiles struct {
	files *fake.Fs
}

func (f fakeFiles) Stat(path string) (
	entry cli.Entry,
	err error,
) {
	found, err := f.files.Stat(path)
	if err != nil {
		return cli.Entry{}, err
	}
	return cli.Entry{ModifiedMs: found.ModifiedMs}, nil
}

func (f fakeFiles) Remove(path string) error {
	return f.files.Remove(path, fake.DepthSingle)
}

func newRunner(repo *fake.Repo) *cli.Runner {
	host := fake.NewHost(repo.Dir())
	return cli.New(fakeProcess{exec: repo.Process()}, host.Clock, fakeFiles{files: host.Fs})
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

func TestServicesRunOverRealRepository(t *testing.T) {
	repo := fake.NewRepo(t)
	repo.Write("a.txt", "changed\n")
	repo.Write("b.txt", "new\n")
	git := wire.NewGit(newRunner(repo))

	snap, err := status.New(git).Read(repo.Dir(), "")
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	kinds := map[string]status.Kind{}
	for _, entry := range snap.Entries {
		kinds[entry.Path] = entry.Kind
	}
	want := map[string]status.Kind{"a.txt": status.KindModified, "b.txt": status.KindUntracked}
	if !maps.Equal(kinds, want) {
		t.Fatalf("kinds = %v, want %v", kinds, want)
	}
	if snap.Branch != "main" {
		t.Fatalf("branch = %q", snap.Branch)
	}

	text, present, err := side.NewGitWorking(git).Read(repo.Dir(), "b.txt")
	if err != nil {
		t.Fatalf("side: %v", err)
	}
	if !present || text != "new\n" {
		t.Fatalf("side = %q present=%v", text, present)
	}
}

func TestOneRunnerSatisfiesEveryGitDependency(t *testing.T) {
	git := wire.NewGit(&scriptedRunner{})
	var (
		_ status.Git = git
		_ diff.Git   = git
		_ side.Git   = git
		_ search.Git = git
		_ merge.Git  = git
	)
}
