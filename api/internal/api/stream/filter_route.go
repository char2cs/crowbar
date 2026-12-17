package stream

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

const threadFactPrefix = "thread."

func (f *Filter) Matching(
	fact event.Fact,
) (
	names []string,
) {
	for _, scope := range routes(fact) {
		if name := scope.String(); f.Holds(name) {
			names = append(names, name)
		}
	}
	return names
}

func routes(
	fact event.Fact,
) (
	scopes []Scope,
) {
	if fact.Space != "" {
		scopes = append(scopes, Scope{Kind: ScopeSpace, Key: fact.Space})
	}
	if fact.Name == event.DecorationsChanged && fact.Space == "" {
		scopes = append(scopes, Scope{Kind: ScopeSpace, Key: fact.Target})
	}
	if strings.HasPrefix(string(fact.Name), threadFactPrefix) && fact.Target != "" {
		scopes = append(scopes, Scope{Kind: ScopeChat, Key: fact.Target})
	}
	if fact.Name == event.OperationLapsed || fact.Name == event.OperationChanged {
		scopes = append(scopes, Scope{Kind: ScopeOperations})
	}
	return scopes
}
