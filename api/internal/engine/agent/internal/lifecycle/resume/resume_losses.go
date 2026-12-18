package resume

import (
	"context"
	"errors"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Losses struct {
	Store port.Ledger
	Live  *live.RunnerLive
	Conns *live.RunnerConns
}

func NewLosses(
	store port.Ledger,
	live *live.RunnerLive,
	conns *live.RunnerConns,
) *Losses {
	return &Losses{Store: store, Live: live, Conns: conns}
}

func (l *Losses) LoseRefusedExit(
	ctx context.Context,
	runnerID string,
	exit live.RunnerExit,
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

func (l *Losses) LoseRefused(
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

func (l *Losses) LoseAPI(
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
		l.Conns.Drop(runner.ID)
	}
}

func (l *Losses) lose(
	ctx context.Context,
	threadID string,
	providerID string,
	sessionID string,
	reason string,
	runnerID string,
) bool {
	rows, _, err := l.Store.Do(context.WithoutCancel(ctx), threadID, func(
		st ledger.State,
	) (
		[]ledger.Row,
		error,
	) {
		return ledger.Lose(st, providerID, sessionID, reason, runnerID)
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

func (l *Losses) noteRefusedRunner(
	threadID string,
	runnerID string,
) {
	view, ok := l.Live.View(threadID)
	ownsRunner := ok && view.Runner.ID == runnerID
	apiOnly := view.Started && view.Runner.TerminalSession == ""
	if ownsRunner && apiOnly {
		l.Live.NoteCause(runnerID, model.AgentExitResumeFailed)
	}
}
