package relay

import (
	"context"
	"log/slog"
	"os"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	blobport "github.com/char2cs/crowbar/api/internal/engine/agent/port/blob"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type threadRelease struct {
	sweep        ledgerport.Sweep
	reader       ledgerport.Reader
	owners       ledgerport.Owners
	refs         ledgerport.Refs
	blobs        blobport.Collector
	forgetReport func(ctx context.Context, threadID string)
	forgetChat   func(chatID string)
	injector     mcpinject.Injector
	threadDir    func(threadID string) string
}

func NewThreadRelease(
	sweep ledgerport.Sweep,
	reader ledgerport.Reader,
	owners ledgerport.Owners,
	refs ledgerport.Refs,
	blobs blobport.Collector,
	forgetReport func(ctx context.Context, threadID string),
	forgetChat func(chatID string),
	injector mcpinject.Injector,
	threadDir func(threadID string) string,
) func(context.Context, modelrecord.Change) {
	release := &threadRelease{
		sweep:        sweep,
		reader:       reader,
		owners:       owners,
		refs:         refs,
		blobs:        blobs,
		forgetReport: forgetReport,
		forgetChat:   forgetChat,
		injector:     injector,
		threadDir:    threadDir,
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
	r.forgetTranscript(context.WithoutCancel(ctx), change.ThreadID)
	r.removeFiles(ctx, change.ThreadID)
}

func (r *threadRelease) forgetTranscript(
	ctx context.Context,
	threadID string,
) {
	refs, err := r.refs.BlobRefs(ctx, threadID)
	if err != nil {
		slog.WarnContext(ctx, "agent: list a deleted thread's tool output", "thread_id", threadID, "err", err)
	}
	if err := r.sweep.Forget(ctx, threadID); err != nil {
		slog.WarnContext(ctx, "agent: forget a deleted thread's transcript", "thread_id", threadID, "err", err)
		return
	}
	for _, ref := range refs {
		r.collect(ctx, ref)
	}
}

func (r *threadRelease) collect(
	ctx context.Context,
	ref string,
) {
	if err := r.blobs.Collect(ctx, ref); err != nil {
		slog.WarnContext(ctx, "agent: remove a deleted thread's tool output", "ref", ref, "err", err)
	}
}

func (r *threadRelease) removeFiles(
	ctx context.Context,
	threadID string,
) {
	if err := os.RemoveAll(r.threadDir(threadID)); err != nil {
		slog.WarnContext(ctx, "agent: remove a deleted thread's files", "thread_id", threadID, "err", err)
	}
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
