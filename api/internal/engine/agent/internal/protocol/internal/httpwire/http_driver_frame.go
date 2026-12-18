package httpwire

import "encoding/json"

type Frame struct {
	Method string
	Params json.RawMessage
	Err    error
}
