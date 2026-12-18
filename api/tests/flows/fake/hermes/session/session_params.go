package session

import "encoding/json"

type SessionParams struct {
	SessionID string          `json:"session_id"`
	Editor    json.RawMessage `json:"editor"`
}
