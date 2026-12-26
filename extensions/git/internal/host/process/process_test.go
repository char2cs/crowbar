package process_test

import (
	"errors"
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	"go.bytecodealliance.org/cm"

	witprocess "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/process"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/process"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/clock"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
	domainprocess "github.com/char2cs/crowbar/extensions/git/tests/fake/process"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/view"
)

type (
	runResult  = cm.Result[witprocess.ErrorShape, uint32, witprocess.Error]
	readResult = cm.Result[witprocess.ErrorShape, cm.Option[witprocess.Chunk], witprocess.Error]
	waitResult = cm.Result[witprocess.ErrorShape, int32, witprocess.Error]
)

type table struct {
	exec     *domainprocess.Exec
	children map[uint32]*domainprocess.Child
	dropped  []uint32
	next     uint32
}

func newTable(faults *fault.Fake) *table {
	return &table{
		exec:     domainprocess.NewExec(faults, ""),
		children: map[uint32]*domainprocess.Child{},
	}
}

func (tb *table) imports() process.Imports {
	return process.Imports{
		Release: handover.Free,
		Run:     tb.run,
		Read:    tb.read,
		Wait:    tb.wait,
		Kill:    func(handle uint32) { tb.children[handle].Kill() },
		Drop:    func(handle uint32) { tb.dropped = append(tb.dropped, handle) },
	}
}

func (tb *table) run(cmd witprocess.Command) (result runResult) {
	started, err := tb.exec.Run(fakeCommand(cmd))
	if err != nil {
		result.SetErr(witError(err))
		return result
	}
	tb.next++
	tb.children[tb.next] = started
	result.SetOK(tb.next)
	return result
}

func (tb *table) read(handle uint32) (result readResult) {
	chunk, found, _ := tb.children[handle].Read()
	switch {
	case !found:
		result.SetOK(cm.None[witprocess.Chunk]())
	case chunk.Stderr:
		result.SetOK(cm.Some(witprocess.ChunkStderr(cm.ToList(chunk.Data))))
	default:
		result.SetOK(cm.Some(witprocess.ChunkStdout(cm.ToList(chunk.Data))))
	}
	return result
}

func (tb *table) wait(handle uint32) (result waitResult) {
	exit, _ := tb.children[handle].Wait()
	result.SetOK(exit)
	return result
}

func fakeCommand(cmd witprocess.Command) (converted domainprocess.Command) {
	converted = domainprocess.Command{
		Template:  cmd.Template,
		Args:      cmd.Args.Slice(),
		Cwd:       cmd.CWD,
		Stdin:     cmd.Stdin.Value().Slice(),
		TimeoutMs: cmd.TimeoutMs.Some(),
	}
	for _, pair := range cmd.Env.Slice() {
		converted.Env = append(converted.Env, view.Pair{Key: pair[0], Value: pair[1]})
	}
	return converted
}

func witError(err error) types.Error {
	var failure fault.Error
	if !errors.As(err, &failure) {
		return types.ErrorFailed(err.Error())
	}
	switch failure.Kind {
	case fault.KindDeniedRefused:
		return types.ErrorDenied(types.DenialRefused(failure.Message))
	case fault.KindDeniedNeedsApproval:
		return types.ErrorDenied(types.DenialNeedsApproval(failure.Message))
	case fault.KindUnavailable:
		return types.ErrorUnavailable(failure.Message)
	case fault.KindInvalid:
		return types.ErrorInvalid(failure.Message)
	case fault.KindNotFound:
		return types.ErrorNotFound(failure.Message)
	case fault.KindConflict:
		return types.ErrorConflict(failure.Revision)
	case fault.KindTimeout:
		return types.ErrorTimeout()
	case fault.KindCancelled:
		return types.ErrorCancelled()
	case fault.KindFull:
		return types.ErrorFull()
	case fault.KindFailed:
		return types.ErrorFailed(failure.Message)
	}
	return types.ErrorFailed(failure.Message)
}

func requireKind(
	t *testing.T,
	err error,
	want problem.ErrorKind,
) {
	t.Helper()
	var failure problem.Error
	if !errors.As(err, &failure) || failure.Kind != want {
		t.Fatalf("got %v, want kind %s", err, want)
	}
}

type runnerCase struct {
	name   string
	script string
	want   cli.Result
}

func (tc runnerCase) run(t *testing.T) {
	table := newTable(fault.NewFaults())
	runner := cli.New(process.New(table.imports()), clock.New(time.Time{}), nil)
	got, err := runner.Run(cli.Request{Template: "sh", Args: []string{"-c", tc.script}, Cwd: t.TempDir()})
	if err != nil || got != tc.want {
		t.Fatalf("got %+v, %v; want %+v", got, err, tc.want)
	}
	if len(table.dropped) != len(table.children) {
		t.Fatalf("dropped %d of %d children", len(table.dropped), len(table.children))
	}
}

func TestNewRunsACommandThroughTheRunner(t *testing.T) {
	cases := []runnerCase{
		{"stdout and stderr", "printf out; printf err >&2; exit 3", cli.Result{Stdout: "out", Stderr: "err", ExitCode: 3}},
		{"silent success", "exit 0", cli.Result{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
