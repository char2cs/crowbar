package jsonrpcwire

import "encoding/json"

type JsonrpcWireFrame struct {
	ID     json.RawMessage   `json:"id,omitempty"`
	Method string            `json:"method,omitempty"`
	Params json.RawMessage   `json:"params,omitempty"`
	Result json.RawMessage   `json:"result,omitempty"`
	Error  *JsonrpcWireError `json:"error,omitempty"`
}
