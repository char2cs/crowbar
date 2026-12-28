package instance

import "errors"

var (
	ErrStart  = errors.New("cannot start")
	ErrJoined = errors.New("joined a run that failed")
)
