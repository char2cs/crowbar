package logtest

import (
	"bytes"
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/loghost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/storagehost/storagetest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
)

func NewLog(
	out *bytes.Buffer,
	clock scope.Clock,
	status loghost.Status,
) *loghost.Log {
	logger := slog.New(slog.NewJSONHandler(out, &slog.HandlerOptions{Level: slog.LevelDebug}))
	return loghost.New(storagetest.Owner, logger, clock, status)
}

type RecordedStatus struct {
	Lines   map[domain.ExtensionID][]loghost.StatusLine
	Failure error
}

func (r *RecordedStatus) Replace(
	_ context.Context,
	extension domain.ExtensionID,
	lines []loghost.StatusLine,
) error {
	r.Lines[extension] = lines
	return r.Failure
}
