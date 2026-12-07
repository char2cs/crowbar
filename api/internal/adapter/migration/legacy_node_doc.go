package migration

type legacyNodeDoc struct {
	ID       string `json:"id"`
	Kind     string `json:"kind"`
	ParentID string `json:"parentId,omitempty"`
	Order    int    `json:"order"`
}
