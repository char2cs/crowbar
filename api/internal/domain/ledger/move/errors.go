package move

import "errors"

var ErrWaits = errors.New("ledger: move waits for its parent thread")
