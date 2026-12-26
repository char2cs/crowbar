package arm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"syscall"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/fault/proxy"

	"github.com/char2cs/crowbar/api/tests/flows/client"
)

const clockPath = "/testhooks/clock"

var ErrEngineClockRefused = errors.New("fault: engine refused clock.advance")

type EngineClock struct {
	locate func() (string, error)
}

func NewEngineClock(
	locate func() (string, error),
) EngineClock {
	return EngineClock{locate: locate}
}

func (c EngineClock) Advance(
	ctx context.Context,
	by time.Duration,
) (
	err error,
) {
	if by < proxy.MinAdvance {
		return fmt.Errorf("advance engine clock %s: %w", by, proxy.ErrAdvanceTooSmall)
	}
	address, err := c.locate()
	if err != nil {
		return fmt.Errorf("advance engine clock: %w", err)
	}
	endpoint, err := client.NewEndpoint(address)
	if err != nil {
		return fmt.Errorf("advance engine clock: %w", err)
	}
	body, err := json.Marshal(engineClockRequest{Millis: by.Milliseconds()})
	if err != nil {
		return fmt.Errorf("advance engine clock: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint.URL(clockPath), bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("advance engine clock: %w", err)
	}
	response, err := endpoint.HTTPClient().Do(request)
	if notRunning(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("advance engine clock: %w", err)
	}
	defer func() { err = errors.Join(err, response.Body.Close()) }()
	if response.StatusCode != http.StatusNoContent {
		return fmt.Errorf("advance engine clock: status %d: %w", response.StatusCode, ErrEngineClockRefused)
	}
	return nil
}

func notRunning(
	err error,
) bool {
	return errors.Is(err, syscall.ECONNREFUSED) || errors.Is(err, fs.ErrNotExist)
}
