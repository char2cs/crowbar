package boot

import (
	"fmt"
	"sync/atomic"

	"github.com/char2cs/crowbar/api/internal/core/bootgate"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

const StartingMessage = "Crowbar is starting"

type Report struct {
	session atomic.Pointer[migrate.Session]
}

func (b *Report) Publish(
	session *migrate.Session,
) {
	b.session.Store(session)
}

func (b *Report) Current() bootgate.Report {
	s := b.session.Load()
	if s == nil {
		return bootgate.Report{State: bootgate.StateMigrating, Message: StartingMessage}
	}
	if h := s.Halt(); h != nil {
		return bootgate.Report{State: bootgate.StateHalted, Message: h.Message, Detail: h}
	}
	p := s.Progress()
	if p.Total == 0 {
		return bootgate.Report{State: bootgate.StateMigrating, Message: StartingMessage}
	}
	return bootgate.Report{
		State:   bootgate.StateMigrating,
		Message: fmt.Sprintf("Crowbar is upgrading its data (step %d of %d: %s)", p.Index, p.Total, p.Step.Name),
		Detail:  progressDetail{Phase: p.Phase.String(), Step: p.Step, Index: p.Index, Total: p.Total},
	}
}
