package catalogue

import "encoding/json"

type EventView struct {
	Name   string          `json:"name"`
	Schema json.RawMessage `json:"schema"`
}
