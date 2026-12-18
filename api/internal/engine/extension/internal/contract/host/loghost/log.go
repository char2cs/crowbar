package loghost

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const (
	extensionAttribute = "extension"
	traceAttribute     = "trace"
)

type Log interface {
	Dropped() uint64
	Write(
		ctx context.Context,
		level runtime.LogLevel,
		msg string,
	) (
		err error,
	)
	Status(
		ctx context.Context,
		lines []runtime.Tuple2[runtime.Tone, string],
	) (
		err error,
	)
}
type log struct {
	owner  domain.ExtensionID
	logger *slog.Logger
	clock  scope.Clock
	status Status
	quota  logQuota
}

func New(
	owner domain.ExtensionID,
	logger *slog.Logger,
	clock scope.Clock,
	status Status,
) Log {
	return &log{owner: owner, logger: logger, clock: clock, status: status}
}

func (l *log) Dropped() uint64 {
	return l.quota.dropped.Load()
}

func (l *log) Write(
	ctx context.Context,
	level runtime.LogLevel,
	msg string,
) (
	err error,
) {
	if !l.quota.admit(l.clock.Now(), len(msg)) {
		return nil
	}
	trace := ""
	if built, bound := bound.Bound(ctx); bound {
		trace = built.TraceID.String()
	}
	l.logger.Log(ctx, slogLevel(level), msg, extensionAttribute, l.owner.String(), traceAttribute, trace)
	return nil
}

func (l *log) Status(
	ctx context.Context,
	lines []runtime.Tuple2[runtime.Tone, string],
) (
	err error,
) {
	replaced := make([]StatusLine, 0, len(lines))
	for _, line := range lines {
		replaced = append(replaced, StatusLine{Tone: line.F0, Text: line.F1})
	}
	if err = l.status.Replace(ctx, l.owner, replaced); err != nil {
		return fmt.Errorf("log: status %s: %w", l.owner, err)
	}
	return nil
}

func slogLevel(
	level runtime.LogLevel,
) slog.Level {
	switch level {
	case runtime.LogLevelDebug:
		return slog.LevelDebug
	case runtime.LogLevelWarn:
		return slog.LevelWarn
	case runtime.LogLevelError:
		return slog.LevelError
	}
	return slog.LevelInfo
}
