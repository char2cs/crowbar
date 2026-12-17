package contribution

import "encoding/json"

type Event struct {
	Name   string
	Schema json.RawMessage
}
