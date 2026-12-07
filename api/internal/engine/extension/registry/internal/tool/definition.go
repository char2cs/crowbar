package tool

import "encoding/json"

type Definition struct {
	Name        string
	Description string
	Schema      json.RawMessage
	ReadOnly    bool
}
