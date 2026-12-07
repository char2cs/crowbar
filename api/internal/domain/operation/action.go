package operation

import "encoding/json"

type Action struct {
	ID     string          `json:"id"`
	Target string          `json:"target"`
	Values json.RawMessage `json:"values,omitempty"`
}
