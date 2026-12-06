package codex

import (
	"encoding/json"
	"fmt"
)

type frame struct {
	JSONRPC string          `json:"jsonrpc,omitempty"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   json.RawMessage `json:"error,omitempty"`
}

func decodeFrame(
	line []byte,
) (
	decoded frame,
	ok bool,
) {
	err := json.Unmarshal(line, &decoded)
	return decoded, err == nil
}

func (f frame) isResponse() bool {
	return f.Method == "" && f.ID != nil
}

func (f frame) isRequest() bool {
	return f.Method != "" && f.ID != nil
}

func (f frame) decode(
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
