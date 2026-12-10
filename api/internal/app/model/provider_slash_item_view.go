package model

type ProviderSlashItemView struct {
	ID          string `json:"id"`
	Kind        string `json:"kind"`
	Label       string `json:"label"`
	Description string `json:"description"`
	InsertText  string `json:"insertText"`
	Source      string `json:"source"`
	Terminal    bool   `json:"terminal,omitempty"`
}
