package problem

import (
	"errors"
	"io/fs"
)

const WorkAtRiskReason = "work-at-risk"

type Error struct {
	Kind     ErrorKind
	Message  string
	Revision uint64
}

func (e Error) Error() string {
	return string(e.Kind) + ": " + e.Message
}

func Invalid(message string) Error {
	return Error{Kind: KindInvalid, Message: message}
}

func Failed(reason string) Error {
	return Error{Kind: KindFailed, Message: reason}
}

func Refused(reason string) Error {
	return Error{Kind: KindRefused, Message: reason}
}

func Conflict(reason string) Error {
	return Error{Kind: KindConflict, Message: reason}
}

func WorkAtRisk(counts string) Error {
	if counts == "" {
		return Refused(WorkAtRiskReason)
	}
	return Refused(WorkAtRiskReason + " " + counts)
}

func IsMissing(err error) bool {
	if errors.Is(err, fs.ErrNotExist) {
		return true
	}
	return AsError(err).Kind == KindNotFound
}

func AsError(err error) Error {
	var guestErr Error
	if errors.As(err, &guestErr) {
		return guestErr
	}
	return Failed(err.Error())
}
