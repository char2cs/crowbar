package stream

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
	switch k {
	case ScopeSpace, ScopeChat, ScopeFiles, ScopeLsp, ScopeDoc:
		return true
	case ScopeOperations:
		return false
	default:
		return false
	}
}
