package model

type FolderWriteDenyView struct {
	Denied bool   `json:"denied"`
	Reason string `json:"reason,omitempty"`
}
