package contribution

import "encoding/json"

type Event struct {
	Name   string          `json:"name"`
	Schema json.RawMessage `json:"schema"`
}
