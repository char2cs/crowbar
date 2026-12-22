package relay

import "encoding/json"

type body struct {
	Token   string          `json:"token"`
	Session string          `json:"session"`
	RPC     json.RawMessage `json:"rpc"`
}
