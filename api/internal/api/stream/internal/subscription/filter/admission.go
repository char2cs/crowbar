package filter

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
)

type Admission struct {
	gates map[subscription.Kind]subscription.Gate
}

func NewAdmission(
	gates map[subscription.Kind]subscription.Gate,
) *Admission {
	return &Admission{gates: gates}
}

func (a *Admission) Admit(
	ctx context.Context,
	raw string,
	held *Filter,
) (
	at subscription.Scope,
	err error,
) {
	if len(raw) > wire.MaxScopeLen {
		return subscription.Scope{}, ErrTooLong
	}
	at, err = subscription.Parse(raw)
	if err != nil {
		return subscription.Scope{}, err
	}
	if held.Holds(at.String()) {
		return at, nil
	}
	if held.Len() >= wire.MaxScopes {
		return subscription.Scope{}, ErrTooManyScopes
	}
	gate, gated := a.gates[at.Kind]
	if !gated {
		return at, nil
	}
	if err := gate.Admit(ctx, at); err != nil {
		return subscription.Scope{}, fmt.Errorf("stream: admit %s: %w", at, err)
	}
	return at, nil
}
