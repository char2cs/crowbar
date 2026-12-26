package process_test

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/trace"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/process"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/launch"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/argument"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

type outputCase struct {
	name       string
	script     string
	stdin      string
	wantStdout string
	wantStderr string
	wantCode   int
}

func checkOutput(
	t *testing.T,
	tt outputCase,
) {
	t.Helper()
	fx := newFixture(t, testLimits())
	spec := fx.shell(ownerA, tt.script)
	spec.Stdin = []byte(tt.stdin)
	proc := fx.run(t, spec)
	got := collect(t, proc)
	code, err := proc.Wait(context.Background())
	require.NoError(t, err)
	require.Equal(t, tt.wantStdout, got.stdout)
	require.Equal(t, tt.wantStderr, got.stderr)
	require.Equal(t, tt.wantCode, code)
}

func TestRunOutputAndExit(t *testing.T) {
	tests := []outputCase{
		{name: "both streams", script: `echo out; echo err >&2; exit 3`, wantStdout: "out\n", wantStderr: "err\n", wantCode: 3},
		{name: "stdin from the call", script: `cat`, stdin: "piped", wantStdout: "piped"},
		{name: "empty stdin", script: `cat; echo end`, wantStdout: "end\n"},
		{name: "no output", script: `exit 0`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkOutput(t, tt) })
	}
}

func TestRunRejectsInvalidSpecs(t *testing.T) {
	fx := newFixture(t, testLimits())
	tests := []struct {
		name   string
		mutate func(spec *launch.Spec)
	}{
		{name: "nul in argument", mutate: func(spec *launch.Spec) { spec.Args = append(spec.Args, "a\x00b") }},
		{name: "nul in program", mutate: func(spec *launch.Spec) { spec.Program = "s\x00h" }},
		{name: "nul in variable", mutate: func(spec *launch.Spec) { spec.Env = []string{"A=\x00"} }},
		{name: "negative timeout", mutate: func(spec *launch.Spec) { spec.Timeout = -time.Second }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spec := fx.shell(ownerA, `exit 0`)
			tt.mutate(&spec)
			_, err := fx.runner.Run(context.Background(), spec)
			require.ErrorIs(t, err, fault.ErrInvalid)
		})
	}
}

func FuzzRunArguments(f *testing.F) {
	for _, seed := range []string{"", "plain", "-c", "a b", "--token=abc", "\x00", "https://u:p@h/x", "é\n"} {
		f.Add(seed)
	}
	f.Fuzz(runWithArgument)
}

func runWithArgument(
	t *testing.T,
	arg string,
) {
	t.Helper()
	fx := newFixture(t, testLimits())
	proc, err := fx.runner.Run(context.Background(), fx.shell(ownerA, `exit 0`, arg))
	if err != nil {
		return
	}
	code, err := proc.Wait(context.Background())
	require.NoError(t, err)
	require.Zero(t, code)
	proc.Drop()
}

func TestDefaultLimits(t *testing.T) {
	limits := process.DefaultLimits()
	require.Equal(t, 4, limits.PerOwner)
	require.Equal(t, 16, limits.Total)
	require.Equal(t, 1<<20, limits.ChildBuffer)
	require.Equal(t, 8<<20, limits.CallOutput)
	require.Equal(t, 10*time.Minute, limits.DefaultTimeout)
	require.Equal(t, 30*time.Minute, limits.MaxTimeout)
	require.Equal(t, 5*time.Second, limits.Grace)
	require.Equal(t, 10*time.Second, limits.DrainWait)
}

func TestRunCapsTheTimeout(t *testing.T) {
	tests := []struct {
		name      string
		requested time.Duration
	}{
		{name: "default", requested: 0},
		{name: "above the cap", requested: time.Hour},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			limits := testLimits()
			limits.DefaultTimeout, limits.MaxTimeout = queueDeadline, queueDeadline
			fx := newFixture(t, limits)
			spec := fx.shell(ownerA, holdScript, newGate(t))
			spec.Timeout = tt.requested
			proc := fx.run(t, spec)
			_, err := proc.Wait(context.Background())
			require.ErrorIs(t, err, fault.ErrTimeout)
		})
	}
}

type dirCase struct {
	name    string
	dir     string
	roots   []string
	want    error
	wantPwd string
}

func checkDir(
	t *testing.T,
	fx fixture,
	tt dirCase,
) {
	t.Helper()
	spec := fx.shell(ownerA, `pwd -P`)
	spec.Dir, spec.Roots = tt.dir, tt.roots
	proc, err := fx.runner.Run(context.Background(), spec)
	require.ErrorIs(t, err, tt.want)
	if tt.want != nil {
		return
	}
	t.Cleanup(proc.Drop)
	require.Equal(t, tt.wantPwd+"\n", collect(t, proc).stdout)
}

func TestRunWorkingDirectory(t *testing.T) {
	fx := newFixture(t, testLimits())
	inside := filepath.Join(fx.dir, "inside")
	require.NoError(t, os.Mkdir(inside, 0o755))
	sibling := fx.dir + "x"
	require.NoError(t, os.Mkdir(sibling, 0o755))
	t.Cleanup(func() { require.NoError(t, os.Remove(sibling)) })
	outside, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	link := filepath.Join(fx.dir, "link")
	require.NoError(t, os.Symlink(outside, link))
	tests := []dirCase{
		{name: "root itself", dir: fx.dir, roots: []string{fx.dir}, wantPwd: fx.dir},
		{name: "below the root", dir: inside, roots: []string{fx.dir}, wantPwd: inside},
		{name: "second root", dir: outside, roots: []string{fx.dir, outside}, wantPwd: outside},
		{name: "relative", dir: "inside", roots: []string{fx.dir}, want: argument.ErrWorkdirNotAbsolute},
		{name: "outside every root", dir: outside, roots: []string{fx.dir}, want: argument.ErrWorkdirOutsideRoots},
		{name: "symlink out of the root", dir: link, roots: []string{fx.dir}, want: argument.ErrWorkdirOutsideRoots},
		{name: "no roots", dir: fx.dir, want: argument.ErrWorkdirOutsideRoots},
		{name: "sibling with the same prefix", dir: sibling, roots: []string{fx.dir}, want: argument.ErrWorkdirOutsideRoots},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkDir(t, fx, tt) })
	}
}

func TestRunEnvironment(t *testing.T) {
	tests := []struct {
		name   string
		passed []string
		want   string
	}{
		{name: "inherited kept and crowbar variables removed", want: "1||"},
		{name: "passed variable added", passed: []string{"A=x"}, want: "1||x"},
		{name: "passed variable overrides inherited", passed: []string{"KEEP=2"}, want: "2||"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fx := newFixture(t, testLimits(), inheritedPair, "CROWBAR_RUNNER_TOKEN=secret")
			spec := fx.shell(ownerA, `printf '%s|%s|%s' "$KEEP" "$CROWBAR_RUNNER_TOKEN" "$A"`)
			spec.Env = tt.passed
			require.Equal(t, tt.want, collect(t, fx.run(t, spec)).stdout)
		})
	}
}

func TestRunPathIncludesTheProgramDirectory(t *testing.T) {
	fx := newFixture(t, testLimits())
	proc := fx.run(t, fx.shell(ownerA, `printf '%s' "$PATH"`))
	require.Contains(t, collect(t, proc).stdout, "/")
}

func slotLimits(
	perOwner int,
	total int,
) (
	limits launch.Limits,
) {
	limits = testLimits()
	limits.PerOwner, limits.Total = perOwner, total
	return limits
}

type slotCase struct {
	name     string
	perOwner int
	total    int
	second   extension.ID
}

func checkWait(
	t *testing.T,
	tt slotCase,
) {
	t.Helper()
	fx := newFixture(t, slotLimits(tt.perOwner, tt.total))
	gate := newGate(t)
	first := fx.run(t, fx.shell(ownerA, holdScript, gate))

	ctx, cancel := context.WithTimeout(context.Background(), queueDeadline)
	defer cancel()
	_, err := fx.runner.Run(ctx, fx.shell(tt.second, `exit 0`))
	require.ErrorIs(t, err, fault.ErrCancelled)

	openGate(t, gate)
	_, err = first.Wait(context.Background())
	require.NoError(t, err)
	first.Drop()
	next := fx.run(t, fx.shell(tt.second, `exit 0`))
	code, err := next.Wait(context.Background())
	require.NoError(t, err)
	require.Zero(t, code)
}

func TestRunWaitsForASlot(t *testing.T) {
	tests := []slotCase{
		{name: "per extension limit", perOwner: 1, total: 8, second: ownerA},
		{name: "total limit", perOwner: 8, total: 1, second: ownerB},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkWait(t, tt) })
	}
}

func TestRunOtherExtensionHasItsOwnSlots(t *testing.T) {
	fx := newFixture(t, slotLimits(1, 8))
	gate := newGate(t)
	fx.run(t, fx.shell(ownerA, holdScript, gate))
	other := fx.run(t, fx.shell(ownerB, `exit 0`))
	_, err := other.Wait(context.Background())
	require.NoError(t, err)
	openGate(t, gate)
}

type scopeCase struct {
	name  string
	scope launch.StopScope
	want  []error
}

func checkScope(
	t *testing.T,
	tt scopeCase,
) {
	t.Helper()
	fx := newFixture(t, testLimits())
	specs := []struct {
		owner    extension.ID
		template string
	}{{ownerA, "git"}, {ownerA, "gh"}, {ownerB, "git"}}
	procs := make([]process.Process, len(specs))
	for index, entry := range specs {
		spec := fx.shell(entry.owner, holdScript, newGate(t))
		spec.Template = entry.template
		procs[index] = fx.run(t, spec)
	}

	fx.runner.Drain(context.Background(), tt.scope)
	for index, proc := range procs {
		ctx, cancel := context.WithTimeout(context.Background(), queueDeadline)
		_, err := proc.Wait(ctx)
		cancel()
		require.ErrorIs(t, err, tt.want[index])
	}
}

func TestDrainScope(t *testing.T) {
	tests := []scopeCase{
		{
			name:  "everything",
			scope: launch.StopScope{},
			want:  []error{fault.ErrCancelled, fault.ErrCancelled, fault.ErrCancelled},
		},
		{
			name:  "one extension",
			scope: launch.StopScope{Owner: ownerA},
			want:  []error{fault.ErrCancelled, fault.ErrCancelled, context.DeadlineExceeded},
		},
		{
			name:  "one grant",
			scope: launch.StopScope{Owner: ownerA, Template: "git"},
			want:  []error{fault.ErrCancelled, context.DeadlineExceeded, context.DeadlineExceeded},
		},
		{
			name:  "one template of every extension",
			scope: launch.StopScope{Template: "git"},
			want:  []error{fault.ErrCancelled, context.DeadlineExceeded, fault.ErrCancelled},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkScope(t, tt) })
	}
}

func TestRunLogLine(t *testing.T) {
	fx := newFixture(t, testLimits())
	spec := fx.shell(ownerA, `exit 2`, "ghp_abcdefghijklmnopqrstuvwxyz0123")
	spec.TraceID = trace.ID("trace-1")
	proc := fx.run(t, spec)
	_, err := proc.Wait(context.Background())
	require.NoError(t, err)
	attrs := attributes(nextRecord(t, fx))
	require.Equal(t, "sh", attrs["program"].String())
	require.Equal(t, "sh", attrs["template"].String())
	require.EqualValues(t, 4, attrs["args"].Int64())
	require.Equal(t, fx.dir, attrs["cwd"].String())
	require.EqualValues(t, 2, attrs["exit"].Int64())
	require.Equal(t, "trace-1", attrs["trace"].String())
	require.NotContains(t, attrs["arguments"].String(), "ghp_abcdefghijklmnopqrstuvwxyz0123")
	require.NotContains(t, attrs, "env")
}

type redactCase struct {
	name   string
	arg    string
	want   string
	secret string
}

func checkRedaction(
	t *testing.T,
	tt redactCase,
) {
	t.Helper()
	fx := newFixture(t, testLimits())
	proc := fx.run(t, fx.shell(ownerA, `exit 0`, tt.arg))
	_, err := proc.Wait(context.Background())
	require.NoError(t, err)

	logged := attributes(nextRecord(t, fx))["arguments"].String()
	require.Contains(t, logged, tt.want)
	if tt.secret != "" {
		require.NotContains(t, logged, tt.secret)
	}
}

func TestLogRedactsSecrets(t *testing.T) {
	tests := []redactCase{
		{name: "github token", arg: "ghp_abcdefghijklmnopqrstuvwxyz0123", want: "***", secret: "abcdefghijklmnopqrstuvwxyz"},
		{name: "gitlab token", arg: "glpat-abcdefghijklmnopqrstuvwxyz", want: "***", secret: "abcdefghijklmnopqrstuvwxyz"},
		{name: "url credentials", arg: "https://user:hunter2@example.com/repo.git", want: "https://***@example.com/repo.git", secret: "hunter2"},
		{name: "authorization header", arg: "Authorization: Bearer abc123", want: "Authorization: ***", secret: "abc123"},
		{name: "token assignment", arg: "token=abc123", want: "token=***", secret: "abc123"},
		{name: "plain", arg: "fetch", want: "fetch"},
		{name: "url without credentials", arg: "https://example.com/a:b@c", want: "https://example.com/a:b@c"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkRedaction(t, tt) })
	}
}

type storedRecord struct {
	Group int    `json:"group"`
	Start string `json:"start"`
	Boot  string `json:"boot"`
}

func recordPaths(
	t *testing.T,
	dir string,
) (
	paths []string,
) {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(dir, "*.json"))
	require.NoError(t, err)
	return paths
}

func soleRecord(
	t *testing.T,
	dir string,
) (
	path string,
	rec storedRecord,
) {
	t.Helper()
	paths := recordPaths(t, dir)
	require.Len(t, paths, 1)
	data, err := os.ReadFile(paths[0])
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(data, &rec))
	return paths[0], rec
}

func TestRunRecordsGroupAndRemovesItAtEnd(t *testing.T) {
	fx := newFixture(t, testLimits())
	gate := newGate(t)
	proc := fx.run(t, fx.shell(ownerA, holdScript, gate))

	path, rec := soleRecord(t, fx.runDir)
	require.Equal(t, strconv.Itoa(rec.Group)+".json", filepath.Base(path))
	require.NotEmpty(t, rec.Start)
	require.NotEmpty(t, rec.Boot)
	info, err := os.Stat(path)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o600), info.Mode().Perm())

	openGate(t, gate)
	_, err = proc.Wait(context.Background())
	require.NoError(t, err)
	require.Eventually(t, func() bool { return len(recordPaths(t, fx.runDir)) == 0 }, waitDeadline, waitInterval)
}

func TestRunProgramNotFound(t *testing.T) {
	fx := newFixture(t, testLimits())
	spec := fx.shell(ownerA, "")
	spec.Program = "crowbar-no-such-program"
	_, err := fx.runner.Run(context.Background(), spec)
	require.ErrorIs(t, err, argument.ErrProgramNotFound)
}

func TestRunOwnSession(t *testing.T) {
	fx := newFixture(t, testLimits())
	proc := fx.run(t, fx.shell(ownerA, `echo $$; read line < "$1"`, newGate(t)))
	chunk, err := proc.Read(context.Background())
	require.NoError(t, err)
	pid, err := strconv.Atoi(strings.TrimSpace(string(chunk.Data)))
	require.NoError(t, err)

	group, groupErr := unix.Getpgid(pid)
	session, sessionErr := unix.Getsid(pid)

	proc.Drop()
	require.NoError(t, groupErr)
	require.NoError(t, sessionErr)
	require.Equal(t, pid, group)
	require.Equal(t, pid, session)
}

func processGone(
	pid string,
) (
	gone bool,
) {
	out, err := exec.CommandContext(context.Background(), "ps", "-o", "stat=", "-p", pid).Output()
	state := strings.TrimSpace(string(out))
	return err != nil || state == "" || strings.HasPrefix(state, "Z")
}

func TestStopReachesTheWholeGroup(t *testing.T) {
	fx := newFixture(t, testLimits())
	proc := fx.run(t, fx.shell(ownerA, `sleep 600 & echo $!; read line < "$1"`, newGate(t)))
	chunk, err := proc.Read(context.Background())
	require.NoError(t, err)
	pid := strings.TrimSpace(string(chunk.Data))
	_, err = strconv.Atoi(pid)
	require.NoError(t, err)

	proc.Drop()
	_, err = proc.Wait(context.Background())
	require.ErrorIs(t, err, fault.ErrCancelled)
	require.Eventually(t, func() bool { return processGone(pid) }, waitDeadline, waitInterval)
}

func TestDrainLetsProcessesFinish(t *testing.T) {
	limits := testLimits()
	limits.DrainWait = waitDeadline
	fx := newFixture(t, limits)
	gate := newGate(t)
	proc := fx.run(t, fx.shell(ownerA, `read line < "$1"; exit 4`, gate))

	drained := make(chan struct{})
	go func() {
		fx.runner.Drain(context.Background(), launch.StopScope{Owner: ownerA})
		close(drained)
	}()
	openGate(t, gate)
	<-drained
	code, err := proc.Wait(context.Background())
	require.NoError(t, err)
	require.Equal(t, 4, code)
}

func TestDrainStopsStragglers(t *testing.T) {
	fx := newFixture(t, testLimits())
	proc := fx.run(t, fx.shell(ownerA, readyHold, newGate(t)))
	_, err := proc.Read(context.Background())
	require.NoError(t, err)

	fx.runner.Drain(context.Background(), launch.StopScope{})
	_, err = proc.Wait(context.Background())
	require.ErrorIs(t, err, fault.ErrCancelled)
}

func TestDrainStopsWhenItsContextEnds(t *testing.T) {
	limits := testLimits()
	limits.DrainWait = waitDeadline
	fx := newFixture(t, limits)
	proc := fx.run(t, fx.shell(ownerA, holdScript, newGate(t)))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	fx.runner.Drain(ctx, launch.StopScope{})
	_, err := proc.Wait(context.Background())
	require.ErrorIs(t, err, fault.ErrCancelled)
}
