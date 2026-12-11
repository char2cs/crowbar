package model

type SlotView struct {
	Extension string          `json:"extension"`
	Status    string          `json:"status"`
	Footer    *SlotFooterView `json:"footer,omitempty"`
}
