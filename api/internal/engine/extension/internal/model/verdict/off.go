package verdict

import "github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"

type Off struct {
	Reason string
}

func (e Off) Error() string { return e.Unwrap().Error() }

func (e Off) Unwrap() error { return fault.Unavailable{Reason: e.Reason} }
