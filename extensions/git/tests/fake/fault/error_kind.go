package fault

type ErrorKind string

const (
	KindDeniedRefused       ErrorKind = "denied-refused"
	KindDeniedNeedsApproval ErrorKind = "denied-needs-approval"
	KindUnavailable         ErrorKind = "unavailable"
	KindInvalid             ErrorKind = "invalid"
	KindNotFound            ErrorKind = "not-found"
	KindConflict            ErrorKind = "conflict"
	KindTimeout             ErrorKind = "timeout"
	KindCancelled           ErrorKind = "cancelled"
	KindFailed              ErrorKind = "failed"
	KindFull                ErrorKind = "full"
)
