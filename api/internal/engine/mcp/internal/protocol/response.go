package protocol

import (
	"encoding/json"
	"fmt"
)

type Response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *RPCError       `json:"error,omitempty"`
}

func NewError(
	id json.RawMessage,
	code int,
	message string,
) Response {
	return Response{JSONRPC: "2.0", ID: id, Error: &RPCError{Code: code, Message: message}}
}

func NewResult(
	id json.RawMessage,
	result any,
) (
	response Response,
	err error,
) {
	raw, err := json.Marshal(result)
	if err != nil {
		return Response{}, fmt.Errorf("mcp: marshal result: %w", err)
	}
	return Response{JSONRPC: "2.0", ID: id, Result: raw}, nil
}

func Encode(resp Response) []byte {
	b, err := json.Marshal(resp)
	if err != nil {
		return []byte(`{"jsonrpc":"2.0","error":{"code":-32603,"message":"encode response"}}`)
	}
	return b
}

func Fail(
	id json.RawMessage,
	code int,
	message string,
) []byte {
	return Encode(NewError(id, code, message))
}

func Reply(
	id json.RawMessage,
	result any,
) []byte {
	resp, err := NewResult(id, result)
	if err != nil {
		return Fail(id, CodeInternalError, "encode result: "+err.Error())
	}
	return Encode(resp)
}
