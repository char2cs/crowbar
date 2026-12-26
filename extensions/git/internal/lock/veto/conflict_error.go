package veto

import (
	"strconv"
)

type ConflictError struct {
	Revision uint64
}

func (e ConflictError) Error() string {
	return "lock: storage revision conflict at " + strconv.FormatUint(e.Revision, 10)
}
