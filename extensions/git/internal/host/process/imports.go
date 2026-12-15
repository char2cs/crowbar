package process

import (
	witprocess "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/process"
	"go.bytecodealliance.org/cm"
)

type Imports struct {
	Run func(
		cmd witprocess.Command,
	) cm.Result[witprocess.ErrorShape, uint32, witprocess.Error]
	Read func(
		handle uint32,
	) cm.Result[witprocess.ErrorShape, cm.Option[witprocess.Chunk], witprocess.Error]
	Wait func(
		handle uint32,
	) cm.Result[witprocess.ErrorShape, int32, witprocess.Error]
	Kill func(handle uint32)
	Drop func(handle uint32)
}
