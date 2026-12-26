package hub

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/browser/internal/contract"
)

const callCap = 60 * time.Second

type hub struct {
	mu          sync.Mutex
	attachments []*attachment
	pending     map[string]pendingCall
	nextID      uint64
	after       func(time.Duration) <-chan time.Time
}

func (h *hub) Attach(peer contract.Peer) (
	session contract.Session,
) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.attachments = append(h.attachments, &attachment{hub: h, peer: peer})
	session = h.attachments[len(h.attachments)-1]
	return session
}

func (h *hub) Tabs(threadID string) (
	raw json.RawMessage,
) {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := []json.RawMessage{}
	for _, attached := range h.attachments {
		out = append(out, attached.tabsOf(threadID)...)
	}
	raw, err := json.Marshal(out)
	if err != nil {
		return json.RawMessage("[]")
	}
	return raw
}

func (h *hub) Do(
	ctx context.Context,
	threadID string,
	op string,
	tabID string,
	args json.RawMessage,
) (
	result json.RawMessage,
	err error,
) {
	attached, err := h.route(threadID, tabID)
	if err != nil {
		return nil, err
	}
	id := h.newRequestID()
	payload, err := encodeRequest(id, threadID, op, tabID, args)
	if err != nil {
		return nil, fmt.Errorf("browser: encode %s: %w", op, err)
	}
	call := pendingCall{attachment: attached, replies: make(chan reply, 1)}
	h.track(id, call)
	defer h.forget(id)
	if sendErr := attached.peer.Send(payload); sendErr != nil {
		return nil, fmt.Errorf("browser: send %s: %w: %w", op, sendErr, contract.ErrNoDesktop)
	}
	return h.await(ctx, op, call.replies)
}

func (h *hub) await(
	ctx context.Context,
	op string,
	replies <-chan reply,
) (
	result json.RawMessage,
	err error,
) {
	select {
	case r := <-replies:
		return r.result, r.err
	case <-ctx.Done():
		return nil, noAnswer(op, ctx.Err())
	case <-h.after(callCap):
		return nil, noAnswer(op, context.DeadlineExceeded)
	}
}

func noAnswer(
	op string,
	cause error,
) (
	err error,
) {
	return fmt.Errorf("browser: %s: no answer from the desktop app: %w", op, cause)
}

func (h *hub) route(
	threadID string,
	tabID string,
) (
	owner *attachment,
	err error,
) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if tabID != "" {
		return h.tabOwner(threadID, tabID)
	}
	return h.defaultOwner(threadID)
}

func (h *hub) tabOwner(
	threadID string,
	tabID string,
) (
	owner *attachment,
	err error,
) {
	for _, attached := range h.attachments {
		if attached.ownsTab(threadID, tabID) {
			return attached, nil
		}
	}
	return nil, contract.ErrUnknownTab
}

func (h *hub) defaultOwner(threadID string) (
	owner *attachment,
	err error,
) {
	if len(h.attachments) == 0 {
		return nil, contract.ErrNoDesktop
	}
	for _, attached := range h.attachments {
		if len(attached.tabsOf(threadID)) > 0 {
			return attached, nil
		}
	}
	return h.attachments[len(h.attachments)-1], nil
}

func (h *hub) newRequestID() (
	id string,
) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.nextID++
	return strconv.FormatUint(h.nextID, 10)
}

func (h *hub) track(
	id string,
	call pendingCall,
) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.pending[id] = call
}

func (h *hub) forget(id string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.pending, id)
}

func (h *hub) settle(
	attached *attachment,
	id string,
	r reply,
) {
	h.mu.Lock()
	call, ok := h.pending[id]
	h.mu.Unlock()
	if ok && call.attachment == attached {
		call.deliver(r)
	}
}

func (h *hub) release(
	attached *attachment,
) (
	orphaned []pendingCall,
) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.attachments = slices.DeleteFunc(h.attachments, func(each *attachment) bool {
		return each == attached
	})
	attached.tabs = nil
	for _, call := range h.pending {
		if call.attachment == attached {
			orphaned = append(orphaned, call)
		}
	}
	return orphaned
}

func New(
	after func(time.Duration) <-chan time.Time,
) (
	bridge contract.Bridge,
) {
	return &hub{
		pending: map[string]pendingCall{},
		after:   after,
	}
}
