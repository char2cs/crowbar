package event

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type Scope struct {
	Kind ScopeKind
	Key  string
}

func ProjectsScope() Scope {
	return Scope{Kind: KindProjects}
}

func ParseScope(
	s string,
) (
	Scope,
	error,
) {
	if ScopeKind(s) == KindProjects {
		return ProjectsScope(), nil
	}
	kind, key, _ := strings.Cut(s, ":")
	if !ScopeKind(kind).keyed() {
		return Scope{}, problem.New(problem.InvalidArgument, fmt.Sprintf("stream: unknown scope kind %q", kind))
	}
	if key == "" {
		return Scope{}, problem.New(problem.InvalidArgument, fmt.Sprintf("stream: scope %q names no key", s))
	}
	return Scope{Kind: ScopeKind(kind), Key: key}, nil
}

func (s Scope) String() string {
	if s.Key == "" {
		return string(s.Kind)
	}
	return string(s.Kind) + ":" + s.Key
}
