package jsonrpcwire

import "encoding/json"

type JsonrpcWireError struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data,omitempty"`
}
