package shell

import "encoding/json"

const statusError = "error"

type Reply struct {
	State
	ID       uint64          `json:"id"`
	Status   string          `json:"status"`
	Message  string          `json:"message"`
	Elements json.RawMessage `json:"elements"`
	Value    string          `json:"value"`
	PNG      string          `json:"png_base64"`
}
