package model

type SlotFooterView struct {
	Fields []SlotFieldView `json:"fields"`
	Submit string          `json:"submit"`
}
