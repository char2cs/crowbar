package ledger

import (
	"maps"
	"slices"
	"time"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/count"
)

type Record struct {
	V       int          `json:"v"`
	Kind    string       `json:"kind"`
	At      time.Time    `json:"at"`
	Run     string       `json:"run"`
	Version string       `json:"version,omitempty"`
	From    *int         `json:"layout_from,omitempty"`
	To      *int         `json:"layout_to,omitempty"`
	Pending []int        `json:"pending,omitempty"`
	Step    int          `json:"step,omitempty"`
	Name    string       `json:"name,omitempty"`
	Phase   string       `json:"phase,omitempty"`
	Key     string       `json:"key,omitempty"`
	Detail  string       `json:"detail,omitempty"`
	Counts  count.Counts `json:"counts,omitempty"`
	Outcome string       `json:"outcome,omitempty"`
	Error   string       `json:"error,omitempty"`
	Path    string       `json:"path,omitempty"`
	Bytes   int64        `json:"bytes,omitempty"`
}

func (r Record) IsCheckpointOf(
	n int,
	name string,
) bool {
	return r.Kind == KindCheckpoint && r.Step == n && r.Name == name
}

func (r Record) IsNoteOf(
	n int,
	name string,
) bool {
	return r.Kind == KindNote && r.Step == n && r.Name == name
}

func (r Record) Detached() Record {
	r.Counts = maps.Clone(r.Counts)
	r.Pending = slices.Clone(r.Pending)
	r.From, r.To = copyInt(r.From), copyInt(r.To)
	return r
}

func copyInt(
	p *int,
) *int {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func LayoutOf(
	p *int,
) int {
	if p == nil {
		return 0
	}
	return *p
}
