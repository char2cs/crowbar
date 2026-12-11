package event

import "errors"

var ErrBehindRetention = errors.New("log: cursor is behind retention")
