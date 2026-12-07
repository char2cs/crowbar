package operation

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const DefaultLeaseTerm = 10 * time.Minute

type Lease struct {
	Until  time.Time `json:"until"`
	Reason string    `json:"reason,omitempty"`
}

func NewLease(
	now time.Time,
) Lease {
	return Lease{Until: now.Add(DefaultLeaseTerm)}
}

func (l Lease) Renew(
	now time.Time,
) Lease {
	if l.Lapsed() {
		return l
	}
	return NewLease(now)
}

func (l Lease) Expired(
	now time.Time,
) bool {
	return l.Lapsed() || !now.Before(l.Until)
}

func (l Lease) Lapse(
	reason string,
) Lease {
	if l.Lapsed() {
		return l
	}
	l.Reason = reason
	return l
}

func (l Lease) Lapsed() bool { return l.Reason != "" }

func (l Lease) Problem() problem.Problem {
	return problem.Problem{Code: problem.Timeout, Message: l.Reason}
}
