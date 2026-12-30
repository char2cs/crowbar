package registry

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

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

func (r *Recorder) Next(
	match func(filechange.Event) bool,
) filechange.Event {
	for {
		if evt, found := r.take(match); found {
			return evt
		}
		<-r.pulse
	}
}

func (r *Recorder) take(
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
	evt = r.changes[i]
	r.changes = slices.Delete(r.changes, 0, i+1)
	return evt, true
}

func (r *Recorder) Await(
	match func(filechange.Event) bool,
	deadline <-chan time.Time,
) bool {
	for {
		if _, found := r.Find(match); found {
			return true
		}
		select {
		case <-r.pulse:
		case <-deadline:
			return false
		}
	}
}

func PathIs(
	rel string,
) func(filechange.Event) bool {
	return func(evt filechange.Event) bool {
		return evt.Path == rel
	}
}

func Change(
	rel string,
	kind filechange.Type,
) func(filechange.Event) bool {
	return func(evt filechange.Event) bool {
		return evt.Path == rel && evt.Type == kind
	}
}

type StubProc struct{ Stops int }

func (p *StubProc) Start(
	context.Context,
) error {
	return nil
}

func (p *StubProc) Retire() {}

func (p *StubProc) Stop() { p.Stops++ }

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
