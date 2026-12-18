package held

import (
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

const heldPerChat = 256

type Held interface {
	Hold(
		chatID string,
		frame Frame,
	) (
		evicted Frame,
		full bool,
	)
	Claim(
		chatID string,
		scope string,
	) []Frame

	ReleaseRunner(
		chatID string,
		runnerID string,
	) []Frame

	Release(
		chatID string,
	) []Frame
}

type held struct {
	mu     sync.Mutex
	byChat map[string][]Frame
}

func NewHeld() Held {
	return &held{byChat: map[string][]Frame{}}
}

func (h *held) Hold(
	chatID string,
	frame Frame,
) (
	evicted Frame,
	full bool,
) {
	h.mu.Lock()
	defer h.mu.Unlock()
	frames := append(h.byChat[chatID], frame)
	if len(frames) <= heldPerChat {
		h.byChat[chatID] = frames
		return Frame{}, false
	}
	h.byChat[chatID] = frames[1:]
	return frames[0], true
}

func (h *held) Claim(
	chatID string,
	scope string,
) []Frame {
	return h.take(chatID, func(frame Frame) bool {
		return Scope(frame.Ev) == scope
	})
}

func (h *held) ReleaseRunner(
	chatID string,
	runnerID string,
) []Frame {
	return h.take(chatID, func(frame Frame) bool {
		return frame.Runner.ID == runnerID
	})
}

func (h *held) Release(
	chatID string,
) []Frame {
	h.mu.Lock()
	defer h.mu.Unlock()
	frames := h.byChat[chatID]
	delete(h.byChat, chatID)
	return frames
}

func (h *held) take(
	chatID string,
	taken func(Frame) bool,
) (
	out []Frame,
) {
	h.mu.Lock()
	defer h.mu.Unlock()
	var kept []Frame
	for _, frame := range h.byChat[chatID] {
		if taken(frame) {
			out = append(out, frame)
			continue
		}
		kept = append(kept, frame)
	}
	h.keep(chatID, kept)
	return out
}

func (h *held) keep(
	chatID string,
	frames []Frame,
) {
	if len(frames) == 0 {
		delete(h.byChat, chatID)
		return
	}
	h.byChat[chatID] = frames
}

func Scope(
	ev model.CanonicalEvent,
) string {
	if ev.Kind == model.HookSubagentResult && ev.Subagent != nil {
		return ev.Subagent.ID
	}
	return ev.SessionID
}
