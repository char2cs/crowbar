package fixture

import (
	"context"
	"log/slog"
)

type recorder struct {
	match func(slog.Record) bool
	got   *[]slog.Record
}

func (r recorder) Enabled(
	context.Context,
	slog.Level,
) bool {
	return true
}

func (r recorder) Handle(
	_ context.Context,
	rec slog.Record,
) error {
	if r.match(rec) {
		*r.got = append(*r.got, rec)
	}
	return nil
}

func (r recorder) WithAttrs([]slog.Attr) slog.Handler { return r }

func (r recorder) WithGroup(string) slog.Handler { return r }
