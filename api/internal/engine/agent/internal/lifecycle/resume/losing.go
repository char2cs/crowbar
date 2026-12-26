package resume

import (
	"context"
	"errors"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	runnerdep "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runner"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	modelrunner "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type losing struct {
	store ledgerport.Ledger
	live  table.Table[runnerexit.Exit]
	conns registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]]
}

func NewLosses(
	store ledgerport.Ledger,
	live table.Table[runnerexit.Exit],
	conns registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]],
) runnerdep.Losses {
	return &losing{store: store, live: live, conns: conns}
}

func (l *losing) LoseRefusedExit(
	ctx context.Context,
	runnerID string,
	exit runnerexit.Exit,
) string {
	watch := exit.Resume
	if watch.SessionID == "" {
		return ""
	}
	reason, refused := spawn.RefusedResume(watch.Descriptor, exit.Code, exit.Screen)
	if !refused || !l.lose(ctx, watch.ThreadID, watch.ProviderID, watch.SessionID, reason, runnerID) {
		return ""
	}
	return model.AgentExitResumeFailed
}

func (l *losing) LoseRefused(
	ctx context.Context,
	threadID string,
	providerID string,
	sessionID string,
	reason string,
	runnerID string,
) {
	if l.lose(ctx, threadID, providerID, sessionID, reason, runnerID) {
		l.noteRefusedRunner(threadID, runnerID)
	}
}

func (l *losing) LoseAPI(
	ctx context.Context,
	threadID string,
	runner model.Runner,
	sessionID string,
	cause error,
) {
	if !errors.Is(cause, protocol.ErrApidriverSessionLost) {
		return
	}
	l.LoseRefused(ctx, threadID, runner.ProviderID, sessionID, cause.Error(), runner.ID)
	if runner.TerminalSession == "" {
		l.conns.Drop(runner.ID)
	}
}

func (l *losing) lose(
	ctx context.Context,
	threadID string,
	providerID string,
	sessionID string,
	reason string,
	runnerID string,
) bool {
	rows, _, err := l.store.Do(context.WithoutCancel(ctx), threadID, func(
		st ledger.State,
	) (
		[]ledger.Row,
		error,
	) {
		return modelrunner.Lose(st, providerID, sessionID, reason, runnerID)
	})
	if err != nil {
		slog.ErrorContext(ctx, "lifecycle: lose a refused session", "thread_id", threadID, "err", err)
		return false
	}
	if len(rows) == 0 {
		return false
	}
	slog.InfoContext(ctx, "lifecycle: the CLI refused the thread's session",
		"thread_id", threadID, "provider", providerID, "session_id", sessionID, "reason", reason)
	return true
}

func (l *losing) noteRefusedRunner(
	threadID string,
	runnerID string,
) {
	view, ok := l.live.View(threadID)
	ownsRunner := ok && view.Runner.ID == runnerID
	apiOnly := view.Started && view.Runner.TerminalSession == ""
	if ownsRunner && apiOnly {
		l.live.NoteCause(runnerID, model.AgentExitResumeFailed)
	}
}
