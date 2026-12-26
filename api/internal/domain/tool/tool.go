package tool

import "encoding/json"

type Tool struct {
	Name        string
	Description string
	InputSchema json.RawMessage
}

const (
	StatusOK       = "ok"
	StatusError    = "error"
	StatusDeclined = "declined"
)
