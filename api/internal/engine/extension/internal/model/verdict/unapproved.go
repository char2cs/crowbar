package verdict

import "github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"

type Unapproved struct {
	Reason string
}

func (e Unapproved) Error() string { return e.Unwrap().Error() }

func (e Unapproved) Unwrap() error { return fault.Failed{Reason: e.Reason} }
