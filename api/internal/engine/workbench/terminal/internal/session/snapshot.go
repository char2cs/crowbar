package session

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/capability"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/spec"
)

const exitAlternateScreen = "\x1b[?1049l\x1b[?47l\x1b[?1047l"

func (s *Session) Snapshot() (
	blob []byte,
	changed bool,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.checkForegroundResetLocked()
	if !s.dirty && s.lastBlob != nil {
		return s.lastBlob, false
	}
	blob = s.serializedBlobLocked()
	s.lastBlob = blob
	s.dirty = false
	return blob, true
}

func (s *Session) serializedBlobLocked() []byte {
	return append([]byte(s.header()), s.serializeLocked()...)
}

func (s *Session) ScreenText(since uint64) (
	text string,
	gen uint64,
	changed bool,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.model.Live() {
		return "", 0, false
	}
	if s.screenGen == since {
		return "", s.screenGen, false
	}
	if s.unfinished {
		return "", since, false
	}
	reader, ok := s.model.Input.(capability.ScreenReader)
	if !ok {
		return "", s.screenGen, false
	}
	return reader.ScreenText(), s.screenGen, true
}

func (s *Session) LastScreenText() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	reader, ok := s.model.Input.(capability.ScreenReader)
	if !ok {
		return ""
	}
	return reader.ScreenText()
}

func (s *Session) ScreenState() (
	st terminal.ScreenState,
	ok bool,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	reader, ok := s.model.Input.(capability.ScreenStateReader)
	if !ok {
		return terminal.ScreenState{}, false
	}
	st = reader.ScreenState()
	st.Unfinished = s.unfinished
	return st, true
}

func (s *Session) AwaitScreen(
	ctx context.Context,
	ready func(terminal.ScreenState) bool,
) error {
	for {
		state, moved, ok := s.watchScreen()
		if !ok {
			return terminal.ErrSessionNotFound
		}
		if !state.Unfinished && ready(state) {
			return nil
		}
		select {
		case <-moved:
		case <-s.done:
			return terminal.ErrSessionNotFound
		case <-ctx.Done():
			return context.Cause(ctx)
		}
	}
}

func (s *Session) watchScreen() (
	state terminal.ScreenState,
	moved <-chan struct{},
	ok bool,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	reader, ok := s.model.Input.(capability.ScreenStateReader)
	if !ok {
		return terminal.ScreenState{}, nil, false
	}
	if s.screenMoved == nil {
		s.screenMoved = make(chan struct{})
	}
	if s.unfinished {
		return terminal.ScreenState{Unfinished: true}, s.screenMoved, true
	}
	return reader.ScreenState(), s.screenMoved, true
}

func (s *Session) header() string {
	cols, rows, alt, sb := s.model.HeaderState()
	if alt {
		return spec.AltHeader(cols, rows, sb)
	}
	return spec.Header(cols, rows, sb)
}

func (s *Session) InjectLocal(
	b []byte,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.injectLocalLocked(b)
}

func (s *Session) injectLocalLocked(
	b []byte,
) {
	if !s.model.Live() {
		return
	}
	if _, _, alt, _ := s.model.HeaderState(); alt {
		s.writeModelLocked([]byte(exitAlternateScreen))
	}
	s.writeModelLocked(b)
	s.dirty = true
	s.lastBlob = nil
}

func (s *Session) ForceSuspendSnapshot(
	notice []byte,
) []byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.mutateModelLocked(s.model.OnForegroundReset)
	s.injectLocalLocked(notice)
	blob := s.serializedBlobLocked()
	s.dirty = false
	s.lastBlob = blob
	return blob
}

func (s *Session) Health() (
	degraded bool,
	parsePanics int,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	parsePanics = s.modelPanics
	if h, ok := s.model.Input.(capability.Health); ok {
		degraded = h.Degraded()
		parsePanics += h.ParsePanics()
	}
	return degraded, parsePanics
}

func (s *Session) ModelBytes() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	cols, rows, _, _ := s.model.HeaderState()
	return s.model.ModelBytes() + int64(len(s.lastBlob)) + s.renderer.GridBytes(cols, rows)
}

func (s *Session) DropCachedBlob() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.lastBlob == nil {
		return 0
	}
	n := int64(len(s.lastBlob))
	s.lastBlob = nil
	s.dirty = true
	return n
}
