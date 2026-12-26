package storageop

import (
	"github.com/char2cs/crowbar/api/internal/domain/storage"
)

type StorageOpKind = storage.OpKind

const (
	StorageSet    = storage.Set
	StorageDelete = storage.Delete
)
