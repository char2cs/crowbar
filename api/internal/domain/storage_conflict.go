package domain

import (
	"strconv"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrStorageConflict = problem.New(problem.Conflict, "conflict")

type StorageConflict struct {
	Revision uint64
}

func (e StorageConflict) Error() string {
	return ErrStorageConflict.Error() + ": current revision " + strconv.FormatUint(e.Revision, 10)
}

func (e StorageConflict) Unwrap() error { return ErrStorageConflict }
