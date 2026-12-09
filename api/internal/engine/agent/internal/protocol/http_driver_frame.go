package protocol

import "encoding/json"

type HTTPDriverFrame struct {
	Method string
	Params json.RawMessage
	Err    error
}
