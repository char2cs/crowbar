package transcript

import "sync"

const heldPerChat = 256

type held struct {
	mu     sync.Mutex
	byChat map[string][]heldFrame
}

func newHeld() *held {
	return &held{byChat: map[string][]heldFrame{}}
}

func (h *held) hold(
	chatID string,
	frame heldFrame,
) (
	evicted heldFrame,
	full bool,
) {
	h.mu.Lock()
	defer h.mu.Unlock()
	frames := append(h.byChat[chatID], frame)
	if len(frames) <= heldPerChat {
		h.byChat[chatID] = frames
		return heldFrame{}, false
	}
	h.byChat[chatID] = frames[1:]
	return frames[0], true
}

func (h *held) claim(
	chatID string,
	scope string,
) []heldFrame {
	return h.take(chatID, func(frame heldFrame) bool {
		return heldScope(frame.ev) == scope
	})
}

func (h *held) releaseRunner(
	chatID string,
	runnerID string,
) []heldFrame {
	return h.take(chatID, func(frame heldFrame) bool {
		return frame.runner.ID == runnerID
	})
}

func (h *held) release(
	chatID string,
) []heldFrame {
	h.mu.Lock()
	defer h.mu.Unlock()
	frames := h.byChat[chatID]
	delete(h.byChat, chatID)
	return frames
}

func (h *held) take(
	chatID string,
	taken func(heldFrame) bool,
) (
	out []heldFrame,
) {
	h.mu.Lock()
	defer h.mu.Unlock()
	var kept []heldFrame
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
	frames []heldFrame,
) {
	if len(frames) == 0 {
		delete(h.byChat, chatID)
		return
	}
	h.byChat[chatID] = frames
}
