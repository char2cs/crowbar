package buffer

import (
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/core/logring/stream"
)

type subscriber struct {
	records chan stream.Record
	level   slog.Level
}

func newSubscriber(
	level slog.Level,
) *subscriber {
	return &subscriber{records: make(chan stream.Record, liveBuffer), level: level}
}

func (s *subscriber) wants(
	rec stream.Record,
) bool {
	return rec.Severity >= s.level
}

func (s *subscriber) offer(
	rec stream.Record,
) bool {
	select {
	case s.records <- rec:
		return true
	default:
		return false
	}
}
