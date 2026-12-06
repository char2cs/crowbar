package hermesfake

import "encoding/json"

type sessionParams struct {
	SessionID string          `json:"session_id"`
	Editor    json.RawMessage `json:"editor"`
}
