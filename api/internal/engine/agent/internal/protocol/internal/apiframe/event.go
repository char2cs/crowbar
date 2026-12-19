package apiframe

import "encoding/json"

type Event struct {
	Canonical string
	Raw       []byte
	AskID     json.RawMessage
}
