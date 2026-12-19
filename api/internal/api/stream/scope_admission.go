package stream

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var (
	ErrScopeTooLong  = problem.New(problem.InvalidArgument, "stream: scope too long")
	ErrTooManyScopes = problem.New(problem.InvalidArgument, "stream: too many scopes")
)

type ScopeAdmission struct {
	gates map[ScopeKind]ScopeGate
}

func NewScopeAdmission(
	gates map[ScopeKind]ScopeGate,
) *ScopeAdmission {
	return &ScopeAdmission{gates: gates}
}

func (a *ScopeAdmission) Admit(
	ctx context.Context,
	raw string,
	held *Filter,
) (
	scope Scope,
	err error,
) {
	if len(raw) > wire.MaxScopeLen {
		return Scope{}, ErrScopeTooLong
	}
	scope, err = ParseScope(raw)
	if err != nil {
		return Scope{}, err
	}
	if held.Holds(scope.String()) {
		return scope, nil
	}
	if held.Len() >= wire.MaxScopes {
		return Scope{}, ErrTooManyScopes
	}
	gate, gated := a.gates[scope.Kind]
	if !gated {
		return scope, nil
	}
	if err := gate.Admit(ctx, scope); err != nil {
		return Scope{}, fmt.Errorf("stream: admit %s: %w", scope, err)
	}
	return scope, nil
}
