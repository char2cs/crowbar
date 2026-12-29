package parse

type YAMLError struct {
	Err error
}

func (e *YAMLError) Error() string {
	return e.Err.Error()
}

func (e *YAMLError) Unwrap() error {
	return e.Err
}
