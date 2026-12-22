package writing

import "encoding/json"

type body struct {
	Value json.RawMessage `json:"value"`
	Space string          `json:"space"`
}
