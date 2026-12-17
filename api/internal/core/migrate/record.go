package migrate

import (
	"time"
)

type record struct {
	V       int       `json:"v"`
	Kind    string    `json:"kind"`
	At      time.Time `json:"at"`
	Run     string    `json:"run"`
	Version string    `json:"version,omitempty"`
	From    *int      `json:"layout_from,omitempty"`
	To      *int      `json:"layout_to,omitempty"`
	Pending []int     `json:"pending,omitempty"`
	Step    int       `json:"step,omitempty"`
	Name    string    `json:"name,omitempty"`
	Phase   string    `json:"phase,omitempty"`
	Key     string    `json:"key,omitempty"`
	Detail  string    `json:"detail,omitempty"`
	Counts  Counts    `json:"counts,omitempty"`
	Outcome string    `json:"outcome,omitempty"`
	Error   string    `json:"error,omitempty"`
	Path    string    `json:"path,omitempty"`
	Bytes   int64     `json:"bytes,omitempty"`
}
