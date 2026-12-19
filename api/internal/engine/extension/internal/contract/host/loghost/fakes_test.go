package loghost_test

import (
	"bytes"
	"context"
	"log/slog"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/loghost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type steppingClock struct{ Current time.Time }

func (c *steppingClock) Now() time.Time { return c.Current }

func NewLog(
	out *bytes.Buffer,
	clock scope.Clock,
	status loghost.Status,
) loghost.Log {
	logger := slog.New(slog.NewJSONHandler(out, &slog.HandlerOptions{Level: slog.LevelDebug}))
	return loghost.New(Owner, logger, clock, status)
}

type recordedStatus struct {
	Lines   map[domain.ExtensionID][]loghost.StatusLine
	Failure error
}

func (r *recordedStatus) Replace(
	_ context.Context,
	extension domain.ExtensionID,
	lines []loghost.StatusLine,
) error {
	r.Lines[extension] = lines
	return r.Failure
}

func CallContext() context.Context {
	return bound.Bind(context.Background(), model.Context{SpaceID: "space-1", SpaceRoot: "/work", TraceID: "trace-1"})
}

const Owner domain.ExtensionID = "git"

func Epoch() time.Time {
	return time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
}
