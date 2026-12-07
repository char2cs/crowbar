package fanout

import "errors"

var ErrNoFilter = errors.New("fanout: subscriber needs a filter")
