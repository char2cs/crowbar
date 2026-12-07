package migration

import (
	"errors"
	"io/fs"
)

type ownerOnlyWalk struct {
	narrowed         int64
	unreachable      int64
	firstUnreachable string
}

func (w *ownerOnlyWalk) skip(
	rel string,
	err error,
) (
	failure error,
) {
	if !errors.Is(err, fs.ErrPermission) {
		return err
	}
	if w.unreachable == 0 {
		w.firstUnreachable = rel
	}
	w.unreachable++
	return nil
}
