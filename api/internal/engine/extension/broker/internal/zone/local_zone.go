package zone

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	wallLayout    = "2006-01-02T15:04"
	localName     = "Local"
	farthestShift = 48 * time.Hour
)

type localZone struct {
	file     string
	log      *slog.Logger
	changed  chan struct{}
	data     []byte
	guard    sync.RWMutex
	location *time.Location
}

func follow(
	ctx context.Context,
	file string,
	watched watch,
	log *slog.Logger,
) (
	local *localZone,
	err error,
) {
	data, location, err := load(file)
	if errors.Is(err, fs.ErrNotExist) {
		location, err = time.UTC, nil
	}
	if err != nil {
		return nil, err
	}
	local = &localZone{file: file, log: log, changed: make(chan struct{}, 1), data: data, location: location}
	context.AfterFunc(ctx, func() {
		if err := watched.Close(); err != nil {
			log.Warn("zone: close the watch", "error", err)
		}
	})
	go local.listen(watched)
	return local, nil
}

func (z *localZone) Resolve(
	wall string,
) (
	moment time.Time,
	err error,
) {
	shown, err := time.Parse(wallLayout, wall)
	if err != nil {
		return time.Time{}, fmt.Errorf("zone: resolve %q: %w", wall, err)
	}
	return earliest(shown, z.current()), nil
}

func (z *localZone) Wall(
	moment time.Time,
) (wall string) {
	return moment.In(z.current()).Format(wallLayout)
}

func (z *localZone) Changed() (changes <-chan struct{}) {
	return z.changed
}

func (z *localZone) current() (location *time.Location) {
	z.guard.RLock()
	defer z.guard.RUnlock()
	return z.location
}

func (z *localZone) listen(
	watched watch,
) {
	err := watched.Wait()
	for err == nil {
		z.reload()
		err = watched.Wait()
	}
	if !errors.Is(err, os.ErrClosed) {
		z.log.Error("zone: stopped following the computer's zone", "error", err)
	}
}

func (z *localZone) reload() {
	data, location, err := load(z.file)
	if err != nil {
		z.log.Warn("zone: keep the zone as it was", "error", err)
		return
	}
	if bytes.Equal(data, z.data) {
		return
	}
	z.data = data
	z.replace(location)
	select {
	case z.changed <- struct{}{}:
	default:
	}
}

func (z *localZone) replace(
	location *time.Location,
) {
	z.guard.Lock()
	defer z.guard.Unlock()
	z.location = location
}

func load(
	file string,
) (
	data []byte,
	location *time.Location,
	err error,
) {
	data, err = os.ReadFile(filepath.Clean(file))
	if err != nil {
		return nil, nil, fmt.Errorf("read %s: %w", file, err)
	}
	location, err = time.LoadLocationFromTZData(localName, data)
	if err != nil {
		return nil, nil, fmt.Errorf("parse %s: %w", file, err)
	}
	return data, location, nil
}

func earliest(
	shown time.Time,
	location *time.Location,
) (moment time.Time) {
	from := shown.Add(-farthestShift).In(location)
	for {
		_, offset := from.Zone()
		moment = shown.Add(-time.Duration(offset) * time.Second)
		if moment.Before(from) {
			return from.UTC()
		}
		_, until := from.ZoneBounds()
		reached := !until.After(from) || moment.Before(until)
		if reached {
			return moment
		}
		from = until
	}
}
