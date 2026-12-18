package pool

import (
	"context"
	"log/slog"
)

type Reporter interface {
	Report(ctx context.Context, err error)
}

const reportMessage = "extension pool"

type SlogReporter struct {
	logger *slog.Logger
}

func NewSlogReporter(
	logger *slog.Logger,
) *SlogReporter {
	return &SlogReporter{logger: logger}
}

func (r *SlogReporter) Report(
	ctx context.Context,
	err error,
) {
	r.logger.ErrorContext(ctx, reportMessage, slog.Any("error", err))
}
