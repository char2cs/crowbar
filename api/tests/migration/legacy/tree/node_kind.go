package tree

type NodeKind string

const (
	KindFolder    NodeKind = "folder"
	KindRepo      NodeKind = "repo"
	KindWorkspace NodeKind = "workspace"
	KindChat      NodeKind = "chat"
)
