package domain

type FileChangeEvent struct {
	Type      FileChangeType    `json:"type"`
	Authority DocumentAuthority `json:"authority"`
	Path      string            `json:"path"`
	NewPath   string            `json:"newPath,omitempty"`
	WsID      string            `json:"wsId"`
}
