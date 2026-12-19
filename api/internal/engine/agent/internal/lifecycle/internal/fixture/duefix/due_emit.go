package duefix

import (
	"context"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/due"
)

type DueRecorder struct {
	mu       sync.Mutex
	Spaces   []string
	Payloads []due.Payload
	Err      error
}

func (r *DueRecorder) MoveDue(
	_ context.Context,
	spaceID string,
	payload due.Payload,
) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.Spaces = append(r.Spaces, spaceID)
	r.Payloads = append(r.Payloads, payload)
	return r.Err
}
