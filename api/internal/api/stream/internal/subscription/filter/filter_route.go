package filter

import (
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

const threadFactPrefix = "thread."

func (f *Filter) Matching(
	fact event.Fact,
) (
	names []string,
) {
	if fact.Name == event.Diagnostics {
		return f.holding(subscription.Lsp)
	}
	for _, scope := range routes(fact) {
		if name := scope.String(); f.Holds(name) {
			names = append(names, name)
		}
	}
	return names
}

func (f *Filter) holding(
	kind subscription.Kind,
) (
	names []string,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for name, scope := range f.held {
		if scope.Kind == kind {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names
}

func routes(
	fact event.Fact,
) (
	scopes []subscription.Scope,
) {
	if fact.Space != "" {
		scopes = append(scopes, subscription.Scope{Kind: subscription.Space, Key: fact.Space})
	}
	if namesSpaceAsTarget(fact.Name) && fact.Space == "" {
		scopes = append(scopes, subscription.Scope{Kind: subscription.Space, Key: fact.Target})
	}
	if strings.HasPrefix(string(fact.Name), threadFactPrefix) && fact.Target != "" {
		scopes = append(scopes, subscription.Scope{Kind: subscription.Chat, Key: fact.Target})
	}
	if fact.Name == event.FsChanged {
		scopes = append(scopes,
			subscription.Scope{Kind: subscription.Files, Key: fact.Target},
			subscription.Scope{Kind: subscription.Doc, Key: fact.Target},
		)
	}
	if listedByRoster(fact.Name) {
		scopes = append(scopes, subscription.Scope{Kind: subscription.Spaces})
	}
	if fact.Name == event.OperationLapsed || fact.Name == event.OperationChanged {
		scopes = append(scopes, subscription.Scope{Kind: subscription.Operations})
	}
	return scopes
}

func listedByRoster(
	name event.Name,
) (
	listed bool,
) {
	return name == event.SpaceChanged || name == event.SpaceDeleted || name == event.ExtensionChanged
}

func namesSpaceAsTarget(
	name event.Name,
) (
	named bool,
) {
	return name == event.DecorationsChanged || name == event.SlotChanged
}
