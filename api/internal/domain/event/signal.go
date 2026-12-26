package event

import "encoding/json"

type Signal struct {
	Name     Name
	Target   string
	Revision uint64
	Payload  json.RawMessage
}
