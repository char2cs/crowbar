package request

type MoveThenValues struct {
	ToFolderID string `json:"to-folder-id"`
	ToOwnedKey string `json:"to-owned-key,omitempty"`
	Index      int    `json:"index"`
}
