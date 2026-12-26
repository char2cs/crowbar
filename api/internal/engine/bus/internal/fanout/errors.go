package fanout

import "errors"

var (
	ErrCapacity = errors.New("fanout: subscriber capacity must be positive")
	ErrClosed   = errors.New("fanout: subscriber closed")
	ErrNoFilter = errors.New("fanout: subscriber needs a filter")
	ErrResync   = errors.New("fanout: subscriber fell behind, resync")
)
