package model

import "github.com/char2cs/crowbar/api/internal/domain"

var ErrConflict = domain.ErrStorageConflict

type Conflict = domain.StorageConflict
