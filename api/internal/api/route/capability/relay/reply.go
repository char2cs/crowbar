package relay

import "encoding/json"

type reply struct {
	RPC     json.RawMessage `json:"rpc"`
	Session string          `json:"session,omitempty"`
}
