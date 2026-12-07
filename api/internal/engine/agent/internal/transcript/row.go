package transcript

import (
	"encoding/json"
	"time"
)

type Row struct {
	ChatID  string          `json:"chatId"`
	Seq     int64           `json:"seq"`
	Kind    Kind            `json:"kind"`
	TurnID  string          `json:"turnId,omitempty"`
	Scope   string          `json:"scope,omitempty"`
	At      time.Time       `json:"at"`
	Body    json.RawMessage `json:"body"`
	Trimmed []string        `json:"trimmed,omitempty"`
}
