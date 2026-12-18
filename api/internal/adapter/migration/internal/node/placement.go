package node

type Placement struct {
	ParentID string `json:"parentId,omitempty"`
	Order    int    `json:"order"`
}
