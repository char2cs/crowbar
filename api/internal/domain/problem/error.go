package problem

type Error struct {
	Code    Code
	Message string
	Data    any
	Err     error
}

func (e *Error) Error() string {
	switch {
	case e.Err == nil:
		return e.Message
	case e.Message == "":
		return e.Err.Error()
	default:
		return e.Message + ": " + e.Err.Error()
	}
}

func (e *Error) Unwrap() error {
	return e.Err
}

func New(
	code Code,
	message string,
) *Error {
	return &Error{Code: code, Message: message}
}

var (
	ErrNotFound         = New(NotFound, "not found")
	ErrUnauthorized     = New(Unauthorized, "unauthorized")
	ErrLocked           = New(Locked, "workspace locked")
	ErrInvalidArgument  = New(InvalidArgument, "invalid argument")
	ErrUnavailable      = New(Unavailable, "service unavailable")
	ErrConflict         = New(Conflict, "conflict")
	ErrUnprocessable    = New(Unprocessable, "unprocessable entity")
	ErrTimeout          = New(Timeout, "gateway timeout")
	ErrBadGateway       = New(BadGateway, "bad gateway")
	ErrFailedDependency = New(FailedDependency, "failed dependency")
)

func sentinels() []*Error {
	return []*Error{
		ErrNotFound, ErrUnauthorized, ErrLocked, ErrInvalidArgument, ErrUnavailable, ErrConflict,
		ErrUnprocessable, ErrTimeout, ErrBadGateway, ErrFailedDependency,
	}
}
