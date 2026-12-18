package contract

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

const (
	extensionAttribute = "extension"
	traceAttribute     = "trace"
)

type Log struct {
	owner  domain.ExtensionID
	logger *slog.Logger
	clock  ContextClock
	status LogStatus
	quota  logQuota
}

func NewLog(
	owner domain.ExtensionID,
	logger *slog.Logger,
	clock ContextClock,
	status LogStatus,
) *Log {
	return &Log{owner: owner, logger: logger, clock: clock, status: status}
}

func (l *Log) Dropped() uint64 {
	return l.quota.dropped.Load()
}

func (l *Log) Write(
	ctx context.Context,
	level wit.LogLevel,
	msg string,
) (
	err error,
) {
	if !l.quota.admit(l.clock.Now(), len(msg)) {
		return nil
	}
	trace := ""
	if built, bound := Bound(ctx); bound {
		trace = built.TraceID.String()
	}
	l.logger.Log(ctx, slogLevel(level), msg, extensionAttribute, l.owner.String(), traceAttribute, trace)
	return nil
}

func (l *Log) Status(
	ctx context.Context,
	lines []wit.Tuple2[wit.Tone, string],
) (
	err error,
) {
	replaced := make([]LogStatusLine, 0, len(lines))
	for _, line := range lines {
		replaced = append(replaced, LogStatusLine{Tone: line.F0, Text: line.F1})
	}
	if err = l.status.Replace(ctx, l.owner, replaced); err != nil {
		return fmt.Errorf("log: status %s: %w", l.owner, err)
	}
	return nil
}

func slogLevel(
	level wit.LogLevel,
) slog.Level {
	switch level {
	case wit.LogLevelDebug:
		return slog.LevelDebug
	case wit.LogLevelWarn:
		return slog.LevelWarn
	case wit.LogLevelError:
		return slog.LevelError
	}
	return slog.LevelInfo
}
