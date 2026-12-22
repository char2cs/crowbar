package frame

import "encoding/json"

type Frame struct {
	Method string          `json:"method"`
	ID     json.RawMessage `json:"id"`
}
