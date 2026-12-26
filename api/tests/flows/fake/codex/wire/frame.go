package wire

import (
	"encoding/json"
	"fmt"
)

type Frame struct {
	JSONRPC string          `json:"jsonrpc,omitempty"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   json.RawMessage `json:"error,omitempty"`
}

func DecodeFrame(
	line []byte,
) (
	decoded Frame,
	ok bool,
) {
	err := json.Unmarshal(line, &decoded)
	return decoded, err == nil
}

func (f Frame) IsResponse() bool {
	return f.Method == "" && f.ID != nil
}

func (f Frame) IsRequest() bool {
	return f.Method != "" && f.ID != nil
}

func (f Frame) Decode(
	target any,
) error {
	if len(f.Params) == 0 {
		return nil
	}
	if err := json.Unmarshal(f.Params, target); err != nil {
		return fmt.Errorf("decode %s params: %w", f.Method, err)
	}
	return nil
}
