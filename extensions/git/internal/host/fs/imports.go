package fs

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	witfs "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/fs"
)

type Imports struct {
	Release handover.Release
	Read    func(
		path string,
		offset uint64,
		length uint32,
	) cm.Result[witfs.ErrorShape, cm.List[uint8], witfs.Error]
	List func(
		path string,
	) cm.Result[witfs.ErrorShape, cm.List[witfs.Entry], witfs.Error]
	Stat func(
		path string,
	) cm.Result[witfs.EntryShape, witfs.Entry, witfs.Error]
	Remove func(
		path string,
		depth witfs.Depth,
	) cm.Result[witfs.Error, struct{}, witfs.Error]
}
