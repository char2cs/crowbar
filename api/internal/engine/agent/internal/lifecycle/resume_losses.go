package lifecycle

import (
	"context"
	"errors"
	"log/slog"

	modelexit "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/exit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type ResumeLosses struct {
	store port.Ledger
	live  *RunnerLive
	conns *RunnerConns
}

func NewResumeLosses(
	store port.Ledger,
	live *RunnerLive,
	conns *RunnerConns,
) *ResumeLosses {
	return &ResumeLosses{store: store, live: live, conns: conns}
}

func (l *ResumeLosses) LoseRefusedExit(
	ctx context.Context,
	runnerID string,
	exit RunnerExit,
) string {
	watch := exit.Resume
	if watch.SessionID == "" {
		return ""
	}
	reason, refused := spawn.RefusedResume(watch.Descriptor, exit.Code, exit.Screen)
	if !refused || !l.lose(ctx, watch.ThreadID, watch.ProviderID, watch.SessionID, reason, runnerID) {
		return ""
	}
	return modelexit.ResumeFailed
}

func (l *ResumeLosses) LoseRefused(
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

func (l *ResumeLosses) LoseAPI(
	ctx context.Context,
	threadID string,
	runner session.Runner,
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

func (l *ResumeLosses) lose(
	ctx context.Context,
	threadID string,
	providerID string,
	sessionID string,
	reason string,
	runnerID string,
) bool {
	rows, _, err := l.store.Do(context.WithoutCancel(ctx), threadID, func(
		st transcript.AliasLedgerState,
	) (
		[]transcript.AliasLedgerRow,
		error,
	) {
		return transcript.LedgerLose(st, providerID, sessionID, reason, runnerID)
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

func (l *ResumeLosses) noteRefusedRunner(
	threadID string,
	runnerID string,
) {
	view, ok := l.live.View(threadID)
	ownsRunner := ok && view.Runner.ID == runnerID
	apiOnly := view.Started && view.Runner.TerminalSession == ""
	if ownsRunner && apiOnly {
		l.live.NoteCause(runnerID, modelexit.ResumeFailed)
	}
}
