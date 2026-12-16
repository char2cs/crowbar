package migration

type legacyNode struct {
	ID       string         `json:"id"`
	Kind     legacyNodeKind `json:"kind"`
	ParentID string         `json:"parentId,omitempty"`
	Order    int            `json:"order"`
	Name     string         `json:"name,omitempty"`
}
