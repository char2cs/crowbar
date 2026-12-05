package runner

import (
	"context"
	"log/slog"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agents"
)

type unviewedChats struct {
	mu    sync.Mutex
	chats map[string]struct{}
}

func newUnviewedChats() *unviewedChats { return &unviewedChats{chats: map[string]struct{}{}} }

func (u *unviewedChats) set(chatID string, unviewed bool) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if unviewed {
		u.chats[chatID] = struct{}{}
		return
	}
	delete(u.chats, chatID)
}

func (u *unviewedChats) has(chatID string) bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	_, ok := u.chats[chatID]
	return ok
}

func (rs *Runners) Viewed(chatID string) {
	rs.unviewed.set(chatID, false)
}

func (rs *Runners) Unviewed(ctx context.Context, chatID string) {
	rs.unviewed.set(chatID, true)
	rs.background.run(ctx, func(ctx context.Context) { rs.endUnviewed(ctx, chatID) })
}

func (rs *Runners) LedgerChanged(chatID string, st ledger.State) {
	if !atRest(st) || !rs.unviewed.has(chatID) {
		return
	}
	rs.background.run(context.Background(), func(ctx context.Context) { rs.endUnviewed(ctx, chatID) })
}

func atRest(st ledger.State) bool {
	compacting, _ := st.Compaction()
	_, moving := st.PendingMove()
	return !st.Busy() && !compacting && !moving && len(st.PendingPrompts()) == 0 && len(st.LiveShells()) == 0
}

func (rs *Runners) endUnviewed(ctx context.Context, chatID string) {
	unlock, err := rs.chatLock.Lock(ctx, chatID)
	if err != nil {
		slog.WarnContext(ctx, "agent: end an unviewed agent: hold the chat", "chat_id", chatID, "err", err)
		return
	}
	live, retiring := rs.retireUnviewed(ctx, chatID)
	unlock()
	if !retiring {
		return
	}
	rs.background.run(ctx, func(ctx context.Context) {
		if err := rs.endMarked(ctx, live); err != nil {
			slog.WarnContext(ctx, "agent: end an unviewed agent", "chat_id", chatID, "runner_id", live.ID, "err", err)
		}
	})
}

func (rs *Runners) retireUnviewed(ctx context.Context, chatID string) (agents.Runner, bool) {
	if !rs.unviewed.has(chatID) {
		return agents.Runner{}, false
	}
	v, ok := rs.live.view(chatID)
	if !ok || v.exiting {
		rs.unviewed.set(chatID, false)
		return agents.Runner{}, false
	}
	st, err := rs.ledger.State(ctx, chatID)
	if err != nil {
		slog.WarnContext(ctx, "agent: end an unviewed agent: read the chat", "chat_id", chatID, "err", err)
		return agents.Runner{}, false
	}
	if !atRest(st) {
		return agents.Runner{}, false
	}
	rs.unviewed.set(chatID, false)
	_, retiring := rs.markEnding(v.runner, domain.AgentExitUnviewed)
	return v.runner, retiring
}
