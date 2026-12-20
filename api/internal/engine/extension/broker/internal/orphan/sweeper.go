package orphan

import (
	"context"
	"log/slog"
	"time"
)

type Sweeper interface {
	Sweep(ctx context.Context) (err error)
}

func NewSweeper(
	dir string,
	grace time.Duration,
	log *slog.Logger,
) (
	sweeper Sweeper,
	err error,
) {
	store, err := openRecords(dir)
	if err != nil {
		return nil, err
	}
	return &reaper{store: store, grace: grace, log: log}, nil
}
