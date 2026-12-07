package stream

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const kindSeparator = ":"

var (
	ErrUnknownScope = problem.New(problem.InvalidArgument, "stream: unknown scope")
	ErrScopeNoKey   = problem.New(problem.InvalidArgument, "stream: scope names no key")
)

type Scope struct {
	Kind ScopeKind
	Key  string
}

func ParseScope(
	raw string,
) (
	scope Scope,
	err error,
) {
	if ScopeKind(raw) == ScopeOperations {
		return Scope{Kind: ScopeOperations}, nil
	}
	kind, key, _ := strings.Cut(raw, kindSeparator)
	if !ScopeKind(kind).keyed() {
		return Scope{}, fmt.Errorf("%w kind %q", ErrUnknownScope, kind)
	}
	if key == "" {
		return Scope{}, fmt.Errorf("%w: %q", ErrScopeNoKey, raw)
	}
	return Scope{Kind: ScopeKind(kind), Key: key}, nil
}

func (s Scope) String() (name string) {
	if s.Key == "" {
		return string(s.Kind)
	}
	return string(s.Kind) + kindSeparator + s.Key
}
