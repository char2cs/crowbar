//go:build tinygo

package importset

import (
	"go.bytecodealliance.org/cm"

	witprocess "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/process"
	"github.com/char2cs/crowbar/extensions/git/internal/host/process"
)

func processImports() process.Imports {
	return process.Imports{
		Run:  run,
		Read: read,
		Wait: wait,
		Kill: kill,
		Drop: drop,
	}
}

func run(cmd witprocess.Command) runResult {
	result := witprocess.Run(cmd)
	if failure := result.Err(); failure != nil {
		return cm.Err[runResult](*failure)
	}
	return cm.OK[runResult](uint32(*result.OK()))
}

func read(handle uint32) cm.Result[witprocess.ErrorShape, cm.Option[witprocess.Chunk], witprocess.Error] {
	return witprocess.Child(handle).Read()
}

func wait(handle uint32) cm.Result[witprocess.ErrorShape, int32, witprocess.Error] {
	return witprocess.Child(handle).Wait()
}

func kill(handle uint32) {
	witprocess.Child(handle).Kill()
}

func drop(handle uint32) {
	witprocess.Child(handle).ResourceDrop()
}
