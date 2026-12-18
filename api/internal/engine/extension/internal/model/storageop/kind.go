package storageop

import "github.com/char2cs/crowbar/api/internal/domain"

type StorageOpKind = domain.StorageOpKind

const (
	StorageSet    = domain.StorageSet
	StorageDelete = domain.StorageDelete
)
