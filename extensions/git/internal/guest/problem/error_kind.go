package problem

type ErrorKind string

const (
	KindRefused       ErrorKind = "refused"
	KindNeedsApproval ErrorKind = "needs-approval"
	KindUnavailable   ErrorKind = "unavailable"
	KindInvalid       ErrorKind = "invalid"
	KindNotFound      ErrorKind = "not-found"
	KindConflict      ErrorKind = "conflict"
	KindTimeout       ErrorKind = "timeout"
	KindCancelled     ErrorKind = "cancelled"
	KindFailed        ErrorKind = "failed"
	KindFull          ErrorKind = "full"
)
