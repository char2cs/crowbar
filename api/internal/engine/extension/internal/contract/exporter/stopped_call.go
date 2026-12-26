package exporter

type stoppedCall struct {
	said  string
	cause error
}

func (s stoppedCall) Error() string {
	return s.said
}

func (s stoppedCall) Unwrap() error {
	return s.cause
}
