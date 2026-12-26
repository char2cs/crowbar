package folderview

type WriteDenyView struct {
	Denied bool   `json:"denied"`
	Reason string `json:"reason,omitempty"`
}
