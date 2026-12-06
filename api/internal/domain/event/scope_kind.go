package event

import "slices"

type ScopeKind string

const (
	KindProjects ScopeKind = "projects"
	KindChat     ScopeKind = "chat"
	KindWs       ScopeKind = "ws"
	KindGit      ScopeKind = "git"
	KindFiles    ScopeKind = "files"
	KindLsp      ScopeKind = "lsp"
	KindDoc      ScopeKind = "doc"
	KindForge    ScopeKind = "forge"
)

func (k ScopeKind) keyed() bool {
	return slices.Contains([]ScopeKind{KindChat, KindWs, KindGit, KindFiles, KindLsp, KindDoc, KindForge}, k)
}
