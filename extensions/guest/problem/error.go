package problem

import (
	"cmp"
	"errors"
	"io/fs"
	"strings"
)

const (
	WorkAtRiskReason = "work-at-risk"
	chainSeparator   = ": "
)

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
	if err == nil {
		return false
	}
	if errors.Is(err, fs.ErrNotExist) {
		return true
	}
	return AsError(err).Kind == KindNotFound
}

func Readable(
	err error,
	words Words,
) string {
	var explained interface {
		error
		Explain() string
	}
	if errors.As(err, &explained) {
		return explained.Explain()
	}
	var guestErr Error
	if errors.As(err, &guestErr) {
		return said(guestErr, words)
	}
	if chain := err.Error(); !strings.Contains(chain, chainSeparator) {
		return chain
	}
	return words.Unexplained
}

func said(
	failure Error,
	words Words,
) string {
	if failure.Kind == KindTimeout {
		return words.TimedOut
	}
	return cmp.Or(failure.Message, words.Unexplained)
}

func AsError(err error) Error {
	var guestErr Error
	if errors.As(err, &guestErr) {
		return guestErr
	}
	return Failed(err.Error())
}
