package fault

import "errors"

var ErrClosed = errors.New("fanout: subscriber closed")
