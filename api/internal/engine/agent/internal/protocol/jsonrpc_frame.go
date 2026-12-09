package protocol

import "encoding/json"

type JSONRPCFrame struct {
	ID     json.RawMessage
	Method string
	Params json.RawMessage
}
