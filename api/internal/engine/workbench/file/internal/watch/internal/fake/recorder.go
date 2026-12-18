package fake

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Recorder struct {
	mu      sync.Mutex
	changes []domain.FileChangeEvent
	pulse   chan struct{}
}

func NewRecorder() *Recorder {
	return &Recorder{pulse: make(chan struct{}, 1)}
}

func (r *Recorder) OnFileChange(
	_ context.Context,
	evt domain.FileChangeEvent,
) {
	r.mu.Lock()
	r.changes = append(r.changes, evt)
	r.mu.Unlock()
	select {
	case r.pulse <- struct{}{}:
	default:
	}
}

func (r *Recorder) Find(
	match func(domain.FileChangeEvent) bool,
) (
	evt domain.FileChangeEvent,
	found bool,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	i := slices.IndexFunc(r.changes, match)
	if i < 0 {
		return domain.FileChangeEvent{}, false
	}
	return r.changes[i], true
}

func (r *Recorder) Count(
	match func(domain.FileChangeEvent) bool,
) (
	n int,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, evt := range r.changes {
		if match(evt) {
			n++
		}
	}
	return n
}

func (r *Recorder) WaitFor(
	match func(domain.FileChangeEvent) bool,
) domain.FileChangeEvent {
	for {
		if evt, found := r.Find(match); found {
			return evt
		}
		<-r.pulse
	}
}

func PathIs(
	rel string,
) func(domain.FileChangeEvent) bool {
	return func(evt domain.FileChangeEvent) bool {
		return evt.Path == rel
	}
}

func Under(
	rel string,
) func(domain.FileChangeEvent) bool {
	return func(evt domain.FileChangeEvent) bool {
		return strings.HasPrefix(evt.Path, rel+string(filepath.Separator))
	}
}
