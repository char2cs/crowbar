package trial

import (
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/spec"
)

func (a Attempt) Path() string {
	return *a.Spec.Path
}

func (a Attempt) WithState(
	phase spec.Phase,
	detail string,
) spec.Spec {
	next := a.Spec
	next.State = spec.State{Phase: phase, Detail: detail}
	return next
}
