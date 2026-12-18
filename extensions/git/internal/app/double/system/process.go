package system

import (
	"errors"

	witprocess "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/process"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	fakefault "github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	fakepair "github.com/char2cs/crowbar/extensions/git/internal/fake/pair"
	fakeprocess "github.com/char2cs/crowbar/extensions/git/internal/fake/process"
	"github.com/char2cs/crowbar/extensions/git/internal/host/process"
	"go.bytecodealliance.org/cm"
)

type (
	tprocessRunResult  = cm.Result[witprocess.ErrorShape, uint32, witprocess.Error]
	tprocessReadResult = cm.Result[witprocess.ErrorShape, cm.Option[witprocess.Chunk], witprocess.Error]
	tprocessWaitResult = cm.Result[witprocess.ErrorShape, int32, witprocess.Error]
)

type tprocessTable struct {
	exec     *fakeprocess.Exec
	children map[uint32]*fakeprocess.Child
	dropped  []uint32
	next     uint32
}

func ProcessTable(exec *fakeprocess.Exec) process.Imports {
	table := &tprocessTable{
		exec:     exec,
		children: map[uint32]*fakeprocess.Child{},
	}
	return table.imports()
}

func (tb *tprocessTable) imports() process.Imports {
	return process.Imports{
		Run:  tb.run,
		Read: tb.read,
		Wait: tb.wait,
		Kill: func(handle uint32) { tb.children[handle].Kill() },
		Drop: func(handle uint32) { tb.dropped = append(tb.dropped, handle) },
	}
}

func (tb *tprocessTable) run(cmd witprocess.Command) (result tprocessRunResult) {
	started, err := tb.exec.Run(tprocessFakeCommand(cmd))
	if err != nil {
		result.SetErr(tprocessWitError(err))
		return result
	}
	tb.next++
	tb.children[tb.next] = started
	result.SetOK(tb.next)
	return result
}

func (tb *tprocessTable) read(handle uint32) (result tprocessReadResult) {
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

func (tb *tprocessTable) wait(handle uint32) (result tprocessWaitResult) {
	exit, _ := tb.children[handle].Wait()
	result.SetOK(exit)
	return result
}

func tprocessFakeCommand(cmd witprocess.Command) (converted fakeprocess.Command) {
	converted = fakeprocess.Command{
		Template:  cmd.Template,
		Args:      cmd.Args.Slice(),
		Cwd:       cmd.CWD,
		Stdin:     cmd.Stdin.Value().Slice(),
		TimeoutMs: cmd.TimeoutMs.Some(),
	}
	for _, pair := range cmd.Env.Slice() {
		converted.Env = append(converted.Env, fakepair.Pair{Key: pair[0], Value: pair[1]})
	}
	return converted
}

func tprocessWitError(err error) types.Error {
	var failure fakefault.Error
	if !errors.As(err, &failure) {
		return types.ErrorFailed(err.Error())
	}
	switch failure.Kind {
	case fakefault.KindDeniedRefused:
		return types.ErrorDenied(types.DenialRefused(failure.Message))
	case fakefault.KindDeniedNeedsApproval:
		return types.ErrorDenied(types.DenialNeedsApproval(failure.Message))
	case fakefault.KindUnavailable:
		return types.ErrorUnavailable(failure.Message)
	case fakefault.KindInvalid:
		return types.ErrorInvalid(failure.Message)
	case fakefault.KindNotFound:
		return types.ErrorNotFound(failure.Message)
	case fakefault.KindConflict:
		return types.ErrorConflict(failure.Revision)
	case fakefault.KindTimeout:
		return types.ErrorTimeout()
	case fakefault.KindCancelled:
		return types.ErrorCancelled()
	case fakefault.KindFull:
		return types.ErrorFull()
	}
	return types.ErrorFailed(failure.Message)
}
