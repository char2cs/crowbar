package problem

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
