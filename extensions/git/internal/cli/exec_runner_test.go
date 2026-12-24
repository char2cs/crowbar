package cli_test

import (
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/cli/port"
	"github.com/char2cs/crowbar/extensions/git/internal/cli/spawn"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/fs"
)

const repoDir = "/repo"

type reply struct {
	chunks  []spawn.Chunk
	exit    int32
	runErr  error
	readErr error
	waitErr error
}

type scriptedChild struct {
	reply  reply
	next   int
	killed *int
}

func (c *scriptedChild) Read() (
	chunk spawn.Chunk,
	found bool,
	err error,
) {
	if c.reply.readErr != nil {
		return spawn.Chunk{}, false, c.reply.readErr
	}
	if c.next >= len(c.reply.chunks) {
		return spawn.Chunk{}, false, nil
	}
	c.next++
	return c.reply.chunks[c.next-1], true, nil
}

func (c *scriptedChild) Wait() (
	exit int32,
	err error,
) {
	return c.reply.exit, c.reply.waitErr
}

func (c *scriptedChild) Kill() {
	*c.killed++
}

type scriptedProcess struct {
	replies  []reply
	commands []spawn.Command
	killed   int
}

func (p *scriptedProcess) Run(cmd spawn.Command) (
	child spawn.Child,
	err error,
) {
	p.commands = append(p.commands, cmd)
	next := p.replies[len(p.commands)-1]
	if next.runErr != nil {
		return nil, next.runErr
	}
	return &scriptedChild{reply: next, killed: &p.killed}, nil
}

type fakeFiles struct {
	fs *fs.Fs
}

func (f fakeFiles) Stat(path string) (
	entry port.Entry,
	err error,
) {
	found, err := f.fs.Stat(path)
	return port.Entry{ModifiedMs: found.ModifiedMs}, err
}

func (f fakeFiles) Remove(path string) error {
	return f.fs.Remove(path, fs.DepthSingle)
}

type rig struct {
	host    *fake.Host
	process *scriptedProcess
	runner  cli.Runner
}

func newRig(replies ...reply) *rig {
	host := fake.NewHost("")
	process := &scriptedProcess{replies: replies}
	return &rig{host: host, process: process, runner: cli.New(process, host.Clock, fakeFiles{fs: host.Fs})}
}

func stdoutOf(text string) reply {
	return reply{chunks: []spawn.Chunk{{Data: []byte(text)}}}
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

func requireNoError(
	t *testing.T,
	err error,
) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func requireIs(
	t *testing.T,
	err error,
	target error,
) {
	t.Helper()
	if !errors.Is(err, target) {
		t.Fatalf("err = %v, want %v", err, target)
	}
}

const lockFile = "/repo/.git/index.lock"

func lockedReply(stderr string) reply {
	return reply{chunks: []spawn.Chunk{{Stderr: true, Data: []byte(stderr)}}, exit: 128}
}

func (r *rig) lockRemoved() bool {
	_, err := r.host.Fs.Stat(lockFile)
	return err != nil
}

func seedLock(
	t *testing.T,
	r *rig,
	age time.Duration,
) {
	t.Helper()
	requireNoError(t, r.host.Fs.Write(lockFile, nil))
	r.host.Clock.Advance(age)
}

type commandCase struct {
	name      string
	req       cli.Request
	wantMs    uint32
	wantEnv   []spawn.Pair
	wantArgs  []string
	wantStdin []byte
}

func (c commandCase) run(t *testing.T) {
	r := newRig(stdoutOf("ok"))
	_, err := r.runner.Run(c.req)
	requireNoError(t, err)
	want := spawn.Command{Template: c.req.Template, Args: c.wantArgs, Cwd: repoDir, Env: c.wantEnv, Stdin: c.wantStdin, TimeoutMs: c.wantMs}
	requireEqual(t, r.process.commands, []spawn.Command{want})
}

func TestRunnerPassesTimeoutsAndEnv(t *testing.T) {
	scripted := []spawn.Pair{
		{Key: "GIT_OPTIONAL_LOCKS", Value: "0"},
		{Key: "LC_ALL", Value: "C.UTF-8"},
		{Key: "LANGUAGE", Value: "en"},
	}
	cases := []commandCase{
		{name: "git defaults to the local timeout", req: cli.Request{Template: cli.TemplateGit, Cwd: repoDir, Args: []string{"status"}}, wantMs: 60000, wantEnv: scripted, wantArgs: []string{"status"}},
		{name: "a throwaway commit needs no configured identity", req: cli.Request{Template: cli.TemplateGit, Cwd: repoDir, Args: []string{"commit-tree", "tree"}}, wantMs: 60000, wantEnv: append(slices.Clone(scripted),
			spawn.Pair{Key: "GIT_AUTHOR_NAME", Value: "Crowbar"},
			spawn.Pair{Key: "GIT_AUTHOR_EMAIL", Value: "crowbar@localhost"},
			spawn.Pair{Key: "GIT_COMMITTER_NAME", Value: "Crowbar"},
			spawn.Pair{Key: "GIT_COMMITTER_EMAIL", Value: "crowbar@localhost"},
		), wantArgs: []string{"commit-tree", "tree"}},
		{name: "fetch", req: cli.Request{Template: cli.TemplateGit, Cwd: repoDir, Args: []string{"fetch"}, Timeout: cli.TimeoutFetch}, wantMs: 180000, wantEnv: scripted, wantArgs: []string{"fetch"}},
		{name: "fetch prune", req: cli.Request{Template: cli.TemplateGit, Cwd: repoDir, Args: []string{"fetch", "--prune"}, Timeout: cli.TimeoutFetchPrune}, wantMs: 45000, wantEnv: scripted, wantArgs: []string{"fetch", "--prune"}},
		{name: "remote branch check", req: cli.Request{Template: cli.TemplateGit, Cwd: repoDir, Args: []string{"ls-remote"}, Timeout: cli.TimeoutRemoteCheck}, wantMs: 30000, wantEnv: scripted, wantArgs: []string{"ls-remote"}},
		{name: "only the allowed config is passed through", req: cli.Request{Template: cli.TemplateGit, Cwd: repoDir, Args: []string{"-c", "core.quotePath=false", "diff"}}, wantMs: 60000, wantEnv: scripted, wantArgs: []string{"-c", "core.quotePath=false", "diff"}},
		{name: "stdin is forwarded", req: cli.Request{Template: cli.TemplateGit, Cwd: repoDir, Args: []string{"apply"}, Stdin: []byte("patch")}, wantMs: 60000, wantEnv: scripted, wantArgs: []string{"apply"}, wantStdin: []byte("patch")},
		{name: "gh sets no environment", req: cli.Request{Template: cli.TemplateGh, Cwd: repoDir, Args: []string{"pr", "view"}}, wantMs: 60000, wantArgs: []string{"pr", "view"}},
		{name: "glab sets no environment", req: cli.Request{Template: cli.TemplateGlab, Cwd: repoDir, Args: []string{"mr", "view"}}, wantMs: 60000, wantArgs: []string{"mr", "view"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestRunnerRequiresWorkingDirectory(t *testing.T) {
	r := newRig()
	got, err := r.runner.Run(cli.Request{Template: cli.TemplateGit, Args: []string{"status"}})
	requireNoError(t, err)
	requireEqual(t, got, cli.Result{Stderr: "no working directory given", ExitCode: 128})
	requireEqual(t, len(r.process.commands), 0)
}

type retryCase struct {
	name        string
	template    string
	replies     []reply
	lockAge     time.Duration
	noLock      bool
	wantRuns    int
	wantSlept   []time.Duration
	wantExit    int
	wantRemoved bool
}

func (c retryCase) run(t *testing.T) {
	r := newRig(c.replies...)
	if !c.noLock {
		seedLock(t, r, c.lockAge)
	}
	got, err := r.runner.Run(cli.Request{Template: c.template, Cwd: repoDir})
	requireNoError(t, err)
	requireEqual(t, got.ExitCode, c.wantExit)
	requireEqual(t, len(r.process.commands), c.wantRuns)
	requireEqual(t, r.host.Clock.Slept(), c.wantSlept)
	requireEqual(t, !c.noLock && r.lockRemoved(), c.wantRemoved)
}

func TestRunnerRetriesIndexLock(t *testing.T) {
	locked := lockedReply("fatal: Unable to create '/repo/.git/index.lock': File exists.")
	backoff := []time.Duration{150 * time.Millisecond, 150 * time.Millisecond}
	cases := []retryCase{
		{name: "first attempt succeeds", template: cli.TemplateGit, replies: []reply{stdoutOf("ok")}, noLock: true, wantRuns: 1},
		{name: "second attempt succeeds", template: cli.TemplateGit, replies: []reply{locked, stdoutOf("ok")}, noLock: true, wantRuns: 2, wantSlept: backoff[:1]},
		{name: "other failures are not retried", template: cli.TemplateGit, replies: []reply{{exit: 1}}, noLock: true, wantRuns: 1, wantExit: 1},
		{name: "gh is not retried", template: cli.TemplateGh, replies: []reply{locked}, noLock: true, wantRuns: 1, wantExit: 128},
		{name: "young lock stays", template: cli.TemplateGit, replies: []reply{locked, locked, locked}, lockAge: 9 * time.Second, wantRuns: 3, wantSlept: backoff, wantExit: 128},
		{name: "stale lock is removed and the command runs once more", template: cli.TemplateGit, replies: []reply{locked, locked, locked, stdoutOf("ok")}, lockAge: 10 * time.Second, wantRuns: 4, wantSlept: backoff, wantRemoved: true},
		{name: "stale lock removed but still failing", template: cli.TemplateGit, replies: []reply{locked, locked, locked, locked}, lockAge: time.Hour, wantRuns: 4, wantSlept: backoff, wantExit: 128, wantRemoved: true},
		{name: "unknown lock file stays", template: cli.TemplateGit, replies: []reply{locked, locked, locked}, noLock: true, wantRuns: 3, wantSlept: backoff, wantExit: 128},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestRunnerKeepsLockOutsideFsGrant(t *testing.T) {
	locked := lockedReply("Unable to create '/repo/.git/index.lock': File exists.")
	r := newRig(locked, locked, locked)
	seedLock(t, r, time.Hour)
	r.host.Faults.Inject(fault.CallFsStat, fault.NewError(fault.KindDeniedRefused, "fs"), 1)
	got, err := r.runner.Run(cli.Request{Template: cli.TemplateGit, Cwd: repoDir})
	requireNoError(t, err)
	requireEqual(t, got.ExitCode, 128)
	requireEqual(t, len(r.process.commands), 3)
	requireEqual(t, r.lockRemoved(), false)
}

type lockPathCase struct {
	name        string
	stderr      string
	wantRemoved bool
}

func (c lockPathCase) run(t *testing.T) {
	output := lockedReply(c.stderr + "index.lock': File exists")
	r := newRig(output, output, output, output)
	seedLock(t, r, time.Hour)
	_, err := r.runner.Run(cli.Request{Template: cli.TemplateGit, Cwd: repoDir})
	requireNoError(t, err)
	requireEqual(t, r.lockRemoved(), c.wantRemoved)
}

func TestLockPathIsReadFromStderr(t *testing.T) {
	cases := []lockPathCase{
		{name: "plain message", stderr: "fatal: Unable to create '/repo/.git/", wantRemoved: true},
		{name: "skips a non lock path before the lock", stderr: "Unable to create '/repo/other': x\nUnable to create '/repo/.git/", wantRemoved: true},
		{name: "no path in message"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
