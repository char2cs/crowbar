package mcp

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/rpc"
)

type mcpResponse struct {
	ID     json.RawMessage `json:"id"`
	Result json.RawMessage `json:"result"`
	Error  *rpc.Failure    `json:"error"`
}
