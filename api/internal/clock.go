package internal

import (
	"errors"
	"io/fs"
	"os"
	"time"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type Clock interface {
	Now() time.Time
	After(
		d time.Duration,
	) <-chan time.Time
	AfterFunc(
		delay time.Duration,
		fire func(),
	) runtime.Timer
	ThreadCPU() (runtime.ThreadCPU, error)
}

type wallClock struct{}

func (wallClock) Now() time.Time {
	return time.Now()
}

func (wallClock) After(
	d time.Duration,
) <-chan time.Time {
	return time.After(d)
}

func (wallClock) AfterFunc(
	delay time.Duration,
	fire func(),
) runtime.Timer {
	return time.AfterFunc(delay, fire)
}

func (wallClock) ThreadCPU() (runtime.ThreadCPU, error) {
	return runtime.NewThreadCPU()
}

type idGenerator struct{}

func (idGenerator) New() string {
	return uuid.NewString()
}

type osPaths struct{}

func (osPaths) Exists(
	path string,
) (
	bool,
	error,
) {
	_, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

func (osPaths) Stat(
	name string,
) (
	fs.FileInfo,
	error,
) {
	return os.Stat(name)
}
