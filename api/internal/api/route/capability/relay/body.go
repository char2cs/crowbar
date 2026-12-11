package relay

import "encoding/json"

type body struct {
	Token string          `json:"token"`
	RPC   json.RawMessage `json:"rpc"`
}
