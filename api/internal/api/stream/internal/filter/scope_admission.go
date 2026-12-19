package filter

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/scope"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
)

type Admission interface {
	Admit(ctx context.Context, raw string, held Filter) (at scope.Scope, err error)
}

type admission struct {
	gates map[scope.Kind]scope.Gate
}

func NewAdmission(
	gates map[scope.Kind]scope.Gate,
) Admission {
	return &admission{gates: gates}
}

func (a *admission) Admit(
	ctx context.Context,
	raw string,
	held Filter,
) (
	at scope.Scope,
	err error,
) {
	if len(raw) > wire.MaxScopeLen {
		return scope.Scope{}, ErrTooLong
	}
	at, err = scope.Parse(raw)
	if err != nil {
		return scope.Scope{}, err
	}
	if held.Holds(at.String()) {
		return at, nil
	}
	if held.Len() >= wire.MaxScopes {
		return scope.Scope{}, ErrTooManyScopes
	}
	gate, gated := a.gates[at.Kind]
	if !gated {
		return at, nil
	}
	if err := gate.Admit(ctx, at); err != nil {
		return scope.Scope{}, fmt.Errorf("stream: admit %s: %w", at, err)
	}
	return at, nil
}
