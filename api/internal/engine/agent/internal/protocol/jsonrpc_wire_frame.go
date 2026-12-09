package protocol

import "encoding/json"

type jsonrpcWireFrame struct {
	ID     json.RawMessage   `json:"id,omitempty"`
	Method string            `json:"method,omitempty"`
	Params json.RawMessage   `json:"params,omitempty"`
	Result json.RawMessage   `json:"result,omitempty"`
	Error  *jsonrpcWireError `json:"error,omitempty"`
}
