package snapshot

import "encoding/json"

type Record struct {
	ID          string          `json:"id"`
	Phase       string          `json:"phase"`
	Working     bool            `json:"working"`
	PendingMove json.RawMessage `json:"pendingMove"`
}

func (r Record) Pending() bool {
	return r.Phase == ""
}

func (r Record) Moving() bool {
	return len(r.PendingMove) > 0
}
