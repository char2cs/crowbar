package model

type SlotFieldView struct {
	ID          string          `json:"id"`
	Label       string          `json:"label"`
	Required    bool            `json:"required"`
	Default     *string         `json:"default,omitempty"`
	Placeholder *string         `json:"placeholder,omitempty"`
	Pattern     *string         `json:"pattern,omitempty"`
	ShowIf      *SlotShowIfView `json:"showIf,omitempty"`
}
