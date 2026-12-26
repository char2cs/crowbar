package kv

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	witstorage "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/storage"
)

type Imports struct {
	Release handover.Release
	Get     func(key string) cm.Result[witstorage.OptionEntryShape, cm.Option[witstorage.Entry], witstorage.Error]
	Set     func(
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
