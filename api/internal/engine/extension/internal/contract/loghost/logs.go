package loghost

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/loghost/logstatus"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witlog "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/log"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const (
	extensionAttribute = "extension"
	traceAttribute     = "trace"
)

type logs struct {
	owner  extension.ID
	logger *slog.Logger
	clock  scope.ContextClock
	status logstatus.Status
	quota  logQuota
}

func New(
	owner extension.ID,
	logger *slog.Logger,
	clock scope.ContextClock,
	status logstatus.Status,
) witlog.Host {
	return &logs{owner: owner, logger: logger, clock: clock, status: status}
}

func (l *logs) Dropped() uint64 {
	return l.quota.dropped.Load()
}

func (l *logs) Write(
	ctx context.Context,
	level witlog.Level,
	msg string,
) (
	err error,
) {
	if !l.quota.Admit(l.clock.Now(), len(msg)) {
		return nil
	}
	trace := ""
	if built, inCall := bound.Bound(ctx); inCall {
		trace = built.TraceID.String()
	}
	l.logger.Log(ctx, slogLevel(level), msg, extensionAttribute, l.owner.String(), traceAttribute, trace)
	return nil
}

func (l *logs) Status(
	ctx context.Context,
	lines []witabi.Tuple2[wittypes.Tone, string],
) (
	err error,
) {
	replaced := make([]logstatus.Line, 0, len(lines))
	for _, line := range lines {
		replaced = append(replaced, logstatus.Line{Tone: line.F0, Text: line.F1})
	}
	if err = l.status.Replace(ctx, l.owner, replaced); err != nil {
		return fmt.Errorf("log: status %s: %w", l.owner, err)
	}
	return nil
}

func (l *logs) Facts(
	ctx context.Context,
	title string,
	rows []witlog.Fact,
) (
	err error,
) {
	if err = l.status.ReplaceFacts(ctx, l.owner, logstatus.Bounded(title, rows)); err != nil {
		return fmt.Errorf("log: facts %s: %w", l.owner, err)
	}
	return nil
}

func slogLevel(
	level witlog.Level,
) slog.Level {
	switch level {
	case witlog.LevelDebug:
		return slog.LevelDebug
	case witlog.LevelInfo:
		return slog.LevelInfo
	case witlog.LevelWarn:
		return slog.LevelWarn
	case witlog.LevelError:
		return slog.LevelError
	}
	return slog.LevelInfo
}
