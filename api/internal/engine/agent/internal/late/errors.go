package late

import "errors"

var ErrUnbound = errors.New("late: value is not bound")
