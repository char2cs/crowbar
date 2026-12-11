package model

import "encoding/json"

type DecorationEntryView struct {
	Owner      string          `json:"owner"`
	Space      string          `json:"space"`
	TargetKind string          `json:"targetKind"`
	TargetID   string          `json:"targetId"`
	Surface    string          `json:"surface"`
	Items      json.RawMessage `json:"items"`
}
