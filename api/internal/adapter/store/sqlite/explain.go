package sqlite

import (
	"errors"
	"io/fs"
	"syscall"
)

const (
	codeReadOnly = 8
	codeCorrupt  = 11
	codeFull     = 13
	codeCantOpen = 14
	codeNotADB   = 26
	codeMask     = 0xff
	noCode       = -1

	explainFull     = "the disk holding Crowbar's data is full"
	explainReadOnly = "Crowbar's data folder is read-only, or Crowbar may not write to it"
	explainDamaged  = "a database file in Crowbar's data folder is damaged"
)

func Explain(
	err error,
) (
	string,
	bool,
) {
	code := sqliteCode(err)
	switch {
	case errors.Is(err, syscall.ENOSPC) || code == codeFull:
		return explainFull, true
	case isReadOnly(err, code):
		return explainReadOnly + refusedPath(err), true
	case code == codeCorrupt || code == codeNotADB:
		return explainDamaged, true
	default:
		return "", false
	}
}

func sqliteCode(
	err error,
) int {
	var coded interface{ Code() int }
	if errors.As(err, &coded) {
		return coded.Code() & codeMask
	}
	return noCode
}

func isReadOnly(
	err error,
	code int,
) bool {
	return errors.Is(err, syscall.EROFS) ||
		errors.Is(err, fs.ErrPermission) ||
		code == codeReadOnly ||
		code == codeCantOpen
}

func refusedPath(
	err error,
) string {
	var pathErr *fs.PathError
	if errors.As(err, &pathErr) && pathErr.Path != "" {
		return " (" + pathErr.Path + ")"
	}
	return ""
}
