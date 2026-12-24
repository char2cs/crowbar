package archive

import (
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"syscall"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrUnwritten = problem.New(problem.Unavailable, "extension files cannot be written")

const (
	primaryResult  = 0xff
	sqliteReadOnly = 8
	sqliteIOFailed = 10
	sqliteFull     = 13
	sqliteCantOpen = 14
)

type storeResult interface {
	error
	Code() int
}

func Unwritten(
	err error,
) error {
	if !WriteFailed(err) {
		return err
	}
	return fmt.Errorf("%w: %w", ErrUnwritten, err)
}

func WriteFailed(
	err error,
) bool {
	return systemRefused(err) || storeRefused(err)
}

func systemRefused(
	err error,
) bool {
	refusals := []error{fs.ErrPermission, syscall.ENOSPC, syscall.EDQUOT, syscall.EROFS, syscall.EIO}
	return slices.ContainsFunc(refusals, func(refusal error) bool { return errors.Is(err, refusal) })
}

func storeRefused(
	err error,
) bool {
	var result storeResult
	if !errors.As(err, &result) {
		return false
	}
	refusals := []int{sqliteReadOnly, sqliteIOFailed, sqliteFull, sqliteCantOpen}
	return slices.Contains(refusals, result.Code()&primaryResult)
}
