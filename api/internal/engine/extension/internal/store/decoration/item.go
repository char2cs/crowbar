package decoration

import "encoding/json"

type Item struct {
	Kind Kind            `json:"kind"`
	Data json.RawMessage `json:"data"`
}
