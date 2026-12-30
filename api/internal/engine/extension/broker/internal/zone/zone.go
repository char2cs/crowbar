package zone

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"time"
)

const SystemFile = "/etc/localtime"

type Zone interface {
	Resolve(wall string) (moment time.Time, err error)
	Wall(moment time.Time) (wall string)
	Changed() (changes <-chan struct{})
}

func New(
	ctx context.Context,
	file string,
	log *slog.Logger,
) (
	local Zone,
	err error,
) {
	watched, err := watchDirectory(filepath.Dir(file))
	if err != nil {
		return nil, fmt.Errorf("zone: %w", err)
	}
	followed, err := follow(ctx, file, watched, log)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("zone: %w", err), watched.Close())
	}
	return followed, nil
}
