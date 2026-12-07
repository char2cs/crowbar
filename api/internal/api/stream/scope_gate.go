package stream

import "context"

type ScopeGate interface {
	Admit(
		ctx context.Context,
		scope Scope,
	) error
}
