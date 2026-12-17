package contribution

import "encoding/json"

type Function struct {
	Name   string
	Input  json.RawMessage
	Result json.RawMessage
}
