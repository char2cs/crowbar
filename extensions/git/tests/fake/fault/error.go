package fault

import "strconv"

type Error struct {
	Kind     ErrorKind
	Message  string
	Revision uint64
}

func NewError(
	kind ErrorKind,
	message string,
) Error {
	return Error{Kind: kind, Message: message}
}

func Conflict(revision uint64) Error {
	return Error{Kind: KindConflict, Message: "revision " + strconv.FormatUint(revision, 10), Revision: revision}
}

func (e Error) Error() string {
	return string(e.Kind) + ": " + e.Message
}
