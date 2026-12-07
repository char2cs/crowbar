package decoration

import "encoding/json"

type Entry struct {
	Key      Key             `json:"key"`
	Items    json.RawMessage `json:"items"`
	Revision uint64          `json:"revision"`
}
