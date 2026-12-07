package fanout

import "errors"

var ErrCapacity = errors.New("fanout: subscriber capacity must be positive")
