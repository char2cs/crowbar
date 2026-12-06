package hermesfake

import "encoding/json"

type mcpResponse struct {
	ID     json.RawMessage `json:"id"`
	Result json.RawMessage `json:"result"`
	Error  *failure        `json:"error"`
}
