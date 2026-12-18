package filter

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/scope"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var (
	ErrScopeTooLong  = problem.New(problem.InvalidArgument, "stream: scope too long")
	ErrTooManyScopes = problem.New(problem.InvalidArgument, "stream: too many scopes")
)

type ScopeAdmission struct {
	gates map[scope.ScopeKind]scope.ScopeGate
}

func NewScopeAdmission(
	gates map[scope.ScopeKind]scope.ScopeGate,
) *ScopeAdmission {
	return &ScopeAdmission{gates: gates}
}

func (a *ScopeAdmission) Admit(
	ctx context.Context,
	raw string,
	held *Filter,
) (
	at scope.Scope,
	err error,
) {
	if len(raw) > event.MaxScopeLen {
		return scope.Scope{}, ErrScopeTooLong
	}
	at, err = scope.ParseScope(raw)
	if err != nil {
		return scope.Scope{}, err
	}
	if held.Holds(at.String()) {
		return at, nil
	}
	if held.Len() >= event.MaxScopes {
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
