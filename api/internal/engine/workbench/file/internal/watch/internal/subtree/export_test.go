package subtree

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/filechange"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/model"
)

type Recorder struct {
	mu      sync.Mutex
	changes []filechange.Event
	pulse   chan struct{}
}

func NewRecorder() *Recorder {
	return &Recorder{pulse: make(chan struct{}, 1)}
}

func (r *Recorder) OnTreeChange(
	_ context.Context,
	_ model.Report,
	evt filechange.Event,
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
	match func(filechange.Event) bool,
) (
	evt filechange.Event,
	found bool,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	i := slices.IndexFunc(r.changes, match)
	if i < 0 {
		return filechange.Event{}, false
	}
	return r.changes[i], true
}

func (r *Recorder) Count(
	match func(filechange.Event) bool,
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
	match func(filechange.Event) bool,
) filechange.Event {
	for {
		if evt, found := r.Find(match); found {
			return evt
		}
		<-r.pulse
	}
}

func PathIs(
	rel string,
) func(filechange.Event) bool {
	return func(evt filechange.Event) bool {
		return evt.Path == rel
	}
}

func Under(
	rel string,
) func(filechange.Event) bool {
	return func(evt filechange.Event) bool {
		return strings.HasPrefix(evt.Path, rel+string(filepath.Separator))
	}
}

type NamedMatcher struct {
	Names []string
}

func (m NamedMatcher) MatchFile(
	absPath string,
) bool {
	return m.matches(absPath)
}

func (m NamedMatcher) MatchDir(
	absPath string,
) bool {
	return m.matches(absPath)
}

func (m NamedMatcher) matches(
	absPath string,
) bool {
	segments := strings.Split(filepath.ToSlash(absPath), "/")
	return slices.ContainsFunc(segments, m.hasName)
}

func (m NamedMatcher) hasName(
	segment string,
) bool {
	return slices.Contains(m.Names, segment)
}
