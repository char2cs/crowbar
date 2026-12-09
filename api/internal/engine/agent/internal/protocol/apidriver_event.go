package protocol

import "encoding/json"

type ApidriverEvent struct {
	Canonical string
	Raw       []byte
	AskID     json.RawMessage
}
