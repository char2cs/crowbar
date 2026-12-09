package review

import "strconv"

type ConflictError struct {
	Revision uint64
}

func (e ConflictError) Error() string {
	return "review: storage revision conflict at " + strconv.FormatUint(e.Revision, 10)
}
