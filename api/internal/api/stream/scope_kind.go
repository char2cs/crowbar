package stream

import "slices"

type ScopeKind string

const (
	ScopeSpace      ScopeKind = "space"
	ScopeChat       ScopeKind = "chat"
	ScopeOperations ScopeKind = "operations"
	ScopeFiles      ScopeKind = "files"
	ScopeLsp        ScopeKind = "lsp"
	ScopeDoc        ScopeKind = "doc"
)

func (k ScopeKind) keyed() (keyed bool) {
	return slices.Contains([]ScopeKind{ScopeSpace, ScopeChat, ScopeFiles, ScopeLsp, ScopeDoc}, k)
}
