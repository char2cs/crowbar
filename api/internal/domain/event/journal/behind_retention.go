package journal

import "errors"

var ErrBehindRetention = errors.New("log: cursor is behind retention")
