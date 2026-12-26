package session

import "encoding/json"

type Params struct {
	SessionID string          `json:"session_id"`
	Editor    json.RawMessage `json:"editor"`
}
