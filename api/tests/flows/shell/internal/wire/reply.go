package wire

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/model"
)

const statusError = "error"

type Reply struct {
	model.State
	ID       uint64          `json:"id"`
	Status   string          `json:"status"`
	Message  string          `json:"message"`
	Elements json.RawMessage `json:"elements"`
	Value    string          `json:"value"`
	PNG      string          `json:"png_base64"`
}
