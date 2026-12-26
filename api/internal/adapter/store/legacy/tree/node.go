package tree

type Node struct {
	ID       string `json:"id"`
	Kind     Kind   `json:"kind"`
	ParentID string `json:"parentId,omitempty"`
	Order    int    `json:"order"`
	Name     string `json:"name,omitempty"`
}
