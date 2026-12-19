package logring

import (
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/core/logring/stream"
)

type Ring interface {
	Wrap(next slog.Handler) slog.Handler

	Stream(since uint64, level slog.Level) stream.Stream
}
