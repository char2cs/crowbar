package proc

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const (
	startingMarker = "daemon: Starting"
	gaveUpMarker   = "daemon: GaveUp"
	stoppedMarker  = "daemon: Stopped"
)

var ErrNeverSettled = errors.New("shell: its daemon supervisor did not give up spawning")

type Supervision struct {
	log  string
	poll time.Duration
	wait time.Duration
}

func NewSupervision(
	log string,
	poll time.Duration,
	wait time.Duration,
) Supervision {
	return Supervision{log: log, poll: poll, wait: wait}
}

func (s Supervision) Settled(
	ctx context.Context,
) error {
	ctx, cancel := context.WithTimeout(ctx, s.wait)
	defer cancel()
	ticker := time.NewTicker(s.poll)
	defer ticker.Stop()
	for {
		gaveUp, err := s.gaveUp()
		if err != nil {
			return fmt.Errorf("await shell supervisor: %w", err)
		}
		if gaveUp {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("await shell supervisor: %w: %w", ErrNeverSettled, context.Cause(ctx))
		case <-ticker.C:
		}
	}
}

func (s Supervision) gaveUp() (
	gaveUp bool,
	err error,
) {
	data, err := os.ReadFile(filepath.Clean(s.log))
	if err != nil {
		return false, err
	}
	latest := bytes.LastIndex(data, []byte(gaveUpMarker))
	relaunched := bytes.LastIndex(data, []byte(startingMarker))
	quit := bytes.LastIndex(data, []byte(stoppedMarker))
	return latest > max(relaunched, quit), nil
}
