package process

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	witprocess "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/process"
)

type Imports struct {
	Release handover.Release
	Run     func(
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
