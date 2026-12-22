package relocation

type moveThenValues struct {
	ToFolderID string `json:"to-folder-id"`
	ToOwnedKey string `json:"to-owned-key,omitempty"`
	Index      int    `json:"index"`
}
