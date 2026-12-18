package jsonrpcwire

import "encoding/json"

type Frame struct {
	ID     json.RawMessage
	Method string
	Params json.RawMessage
}
