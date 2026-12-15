package storage

import (
	witstorage "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/storage"
	"go.bytecodealliance.org/cm"
)

type Imports struct {
	Get func(key string) cm.Result[witstorage.OptionEntryShape, cm.Option[witstorage.Entry], witstorage.Error]
	Set func(
		key string,
		value cm.List[uint8],
		ifRevision cm.Option[uint64],
	) cm.Result[witstorage.ErrorShape, uint64, witstorage.Error]
	Delete func(
		key string,
		ifRevision cm.Option[uint64],
	) cm.Result[witstorage.Error, struct{}, witstorage.Error]
	List func(prefix string) cm.Result[witstorage.ErrorShape, cm.List[string], witstorage.Error]
}
