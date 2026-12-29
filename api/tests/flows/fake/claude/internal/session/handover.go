package session

import (
	"context"
	"strings"
	"sync"

	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/wire"
)

const (
	commandSigil  = "/"
	handedJoiner  = "\n"
	noHookAnswers = ""
)

type handover struct {
	mutex   sync.Mutex
	running *wire.Wire
	handed  []string
	alone   bool

	announcing sync.WaitGroup
	announced  chan struct{}
}

func (h *handover) begin(
	frame wire.Wire,
) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	h.running = &frame
}

func (h *handover) end() {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	h.running = nil
}

func (h *handover) take(
	line string,
) (
	frame wire.Wire,
	announced bool,
) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	if h.running == nil || strings.HasPrefix(line, commandSigil) {
		return wire.Wire{}, false
	}
	h.handed = append(h.handed, line)
	return *h.running, true
}

func (h *handover) wasHanded(
	line string,
) bool {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	if len(h.handed) == 0 || h.handed[0] != line {
		return false
	}
	h.handed = h.handed[1:]
	return true
}

func (s *Session) Overhear(
	ctx context.Context,
	line string,
) {
	line = strings.TrimSpace(line)
	frame, announced := s.handover.take(line)
	if !announced {
		return
	}
	s.handover.inOrder(func() {
		s.config.Emitter.Emit(ctx, wire.EventUserPromptSubmit, noHookAnswers, frame.UserPrompt(line))
	})
}

func (h *handover) inOrder(
	announce func(),
) {
	before, done := h.announced, make(chan struct{})
	h.announced = done
	h.announcing.Go(func() {
		defer close(done)
		if before != nil {
			<-before
		}
		announce()
	})
}

func (s *Session) Take(
	ctx context.Context,
	line string,
) error {
	s.handover.announcing.Wait()
	if !s.handover.wasHanded(line) {
		s.handover.alone = strings.HasPrefix(line, commandSigil)
		return s.Prompt(ctx, line)
	}
	if s.handover.alone {
		return s.Prompt(ctx, line)
	}
	lines := []string{line}
	for next, ok := s.config.Input.NextIf(s.handover.wasHanded); ok; next, ok = s.config.Input.NextIf(s.handover.wasHanded) {
		lines = append(lines, next)
	}
	return s.runHanded(ctx, strings.Join(lines, handedJoiner))
}
