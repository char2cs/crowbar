package fanout

import "errors"

var ErrResync = errors.New("fanout: subscriber fell behind, resync")
