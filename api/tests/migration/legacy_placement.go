package migration

type legacyPlacement struct {
	ParentID string `json:"parentId,omitempty"`
	Order    int    `json:"order"`
}
