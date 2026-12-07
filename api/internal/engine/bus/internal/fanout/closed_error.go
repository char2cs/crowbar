package fanout

import "errors"

var ErrClosed = errors.New("fanout: subscriber closed")
