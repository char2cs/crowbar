package migration

type corpusChat struct {
	legacyChatRecord
	ParentID string `json:"parentId,omitempty"`
	Order    int    `json:"order"`
}
