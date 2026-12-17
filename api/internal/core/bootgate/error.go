package bootgate

const (
	ErrNoReporter   = Error("bootgate: New requires a Reporter")
	ErrNoMiddleware = Error("bootgate: New requires a Middleware")
	ErrNoHandler    = Error("bootgate: Open requires a handler")
)

type Error string

func (e Error) Error() string {
	return string(e)
}
