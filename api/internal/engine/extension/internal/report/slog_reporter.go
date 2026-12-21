package report

import (
	"context"
	"log/slog"
)

const reportMessage = "extension pool"

type slogReporter struct {
	logger *slog.Logger
}

func NewSlog(
	logger *slog.Logger,
) Reporter {
	return &slogReporter{logger: logger}
}

func (r *slogReporter) Report(
	ctx context.Context,
	err error,
) {
	r.logger.ErrorContext(ctx, reportMessage, slog.Any("error", err))
}
