package extension

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/storageop"
)

type StorageOpKind = storageop.StorageOpKind

const (
	StorageSet    = storageop.StorageSet
	StorageDelete = storageop.StorageDelete
)
