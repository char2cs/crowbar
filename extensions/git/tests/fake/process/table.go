package process

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	witprocess "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/process"
	hostprocess "github.com/char2cs/crowbar/extensions/git/internal/host/process"
	fakefault "github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/view"
)

type table struct {
	exec     *Exec
	children map[uint32]*Child
	dropped  []uint32
	next     uint32
}

func Table(exec *Exec) hostprocess.Imports {
	table := &table{
		exec:     exec,
		children: map[uint32]*Child{},
	}
	return table.imports()
}

func (tb *table) imports() hostprocess.Imports {
	return hostprocess.Imports{
		Release: handover.Free,
		Run:     tb.run,
		Read:    tb.read,
		Wait:    tb.wait,
		Kill:    func(handle uint32) { tb.children[handle].Kill() },
		Drop:    func(handle uint32) { tb.dropped = append(tb.dropped, handle) },
	}
}

func (tb *table) run(cmd witprocess.Command) (result cm.Result[witprocess.ErrorShape, uint32, witprocess.Error]) {
	started, err := tb.exec.Run(fakeCommand(cmd))
	if err != nil {
		result.SetErr(fakefault.Wire(err))
		return result
	}
	tb.next++
	tb.children[tb.next] = started
	result.SetOK(tb.next)
	return result
}

func (tb *table) read(handle uint32) (result cm.Result[witprocess.ErrorShape, cm.Option[witprocess.Chunk], witprocess.Error]) {
	chunk, found, err := tb.children[handle].Read()
	if err != nil {
		result.SetErr(fakefault.Wire(err))
		return result
	}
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

func (tb *table) wait(handle uint32) (result cm.Result[witprocess.ErrorShape, int32, witprocess.Error]) {
	exit, err := tb.children[handle].Wait()
	if err != nil {
		result.SetErr(fakefault.Wire(err))
		return result
	}
	result.SetOK(exit)
	return result
}

func fakeCommand(cmd witprocess.Command) (converted Command) {
	converted = Command{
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
