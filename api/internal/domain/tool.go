package domain

import "encoding/json"

type Tool struct {
	Name        string
	Description string
	InputSchema json.RawMessage
}
