package relay

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type threadRelease struct {
	sweep        ledgerport.Sweep
	reader       ledgerport.Reader
	owners       ledgerport.Owners
	forgetReport func(ctx context.Context, threadID string)
	forgetChat   func(chatID string)
	injector     mcpinject.Injector
}

func NewThreadRelease(
	sweep ledgerport.Sweep,
	reader ledgerport.Reader,
	owners ledgerport.Owners,
	forgetReport func(ctx context.Context, threadID string),
	forgetChat func(chatID string),
	injector mcpinject.Injector,
) func(context.Context, modelrecord.Change) {
	release := &threadRelease{
		sweep:        sweep,
		reader:       reader,
		owners:       owners,
		forgetReport: forgetReport,
		forgetChat:   forgetChat,
		injector:     injector,
	}
	return release.changed
}

func (r *threadRelease) changed(
	ctx context.Context,
	change modelrecord.Change,
) {
	if !change.Forgotten {
		return
	}
	r.unbindRelays(context.WithoutCancel(ctx), change.ThreadID)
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
			unbindUnless(ctx, r.owners, r.injector, conversation.RelayID, threadID)
		}
		return nil
	})
	if err != nil {
		slog.WarnContext(ctx, "agent: unbind a deleted thread's relays", "thread_id", threadID, "err", err)
	}
}

func unbindUnless(
	ctx context.Context,
	owners ledgerport.Owners,
	injector mcpinject.Injector,
	relayID string,
	deletedThreadID string,
) {
	owner, owned, err := owners.RelayOwner(ctx, relayID)
	if err != nil {
		slog.WarnContext(ctx, "agent: find a relay's thread", "relay_id", relayID, "err", err)
		return
	}
	if owned && owner != deletedThreadID {
		return
	}
	injector.Unbind(relayID)
}
