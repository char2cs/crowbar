package slotview

type View struct {
	Extension string      `json:"extension"`
	Status    string      `json:"status"`
	Footer    *FooterView `json:"footer,omitempty"`
}
