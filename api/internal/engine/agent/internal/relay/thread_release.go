package relay

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type ThreadRelease interface {
	Changed(
		ctx context.Context,
		change modelrecord.Change,
	)
}

type threadRelease struct {
	sweep        ledgerport.Sweep
	reader       ledgerport.Reader
	forgetReport func(ctx context.Context, threadID string)
	forgetChat   func(chatID string)
	injector     mcpinject.Injector
}

func NewThreadRelease(
	sweep ledgerport.Sweep,
	reader ledgerport.Reader,
	forgetReport func(ctx context.Context, threadID string),
	forgetChat func(chatID string),
	injector mcpinject.Injector,
) ThreadRelease {
	return &threadRelease{sweep: sweep, reader: reader, forgetReport: forgetReport, forgetChat: forgetChat, injector: injector}
}

func (r *threadRelease) Changed(
	ctx context.Context,
	change modelrecord.Change,
) {
	if !change.Forgotten {
		return
	}
	r.unbindRelays(ctx, change.ThreadID)
	r.forgetChat(change.ThreadID)
	r.forgetReport(ctx, change.ThreadID)
	r.sweep.Release(change.ThreadID)
}

func (r *threadRelease) unbindRelays(
	ctx context.Context,
	threadID string,
) {
	err := r.reader.View(ctx, threadID, func(
		state ledger.State,
	) error {
		for _, conversation := range state.Conversations() {
			r.injector.Unbind(conversation.RelayID)
		}
		return nil
	})
	if err != nil {
		slog.WarnContext(ctx, "agent: unbind a deleted thread's relays", "thread_id", threadID, "err", err)
	}
}
