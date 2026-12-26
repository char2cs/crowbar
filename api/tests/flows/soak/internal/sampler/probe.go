package sampler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/harness"
)

const (
	healthPath = "/v1/health"
	statsPath  = "/testhooks/stats"
)

var ErrProbeStatus = errors.New("soak: probe route refused")

type Probe struct {
	endpoint client.Endpoint
	http     *http.Client
	rss      RSSReader
	clock    harness.Clock
	started  time.Time
}

func NewProbe(
	endpoint client.Endpoint,
	rss RSSReader,
	clock harness.Clock,
) Probe {
	return Probe{endpoint: endpoint, http: endpoint.HTTPClient(), rss: rss, clock: clock, started: clock.Now()}
}

func (p Probe) Sample(
	ctx context.Context,
) (
	sample Sample,
	err error,
) {
	var health struct {
		PID         int `json:"pid"`
		DeadLetters int `json:"chatDeadLetters"`
	}
	if err = p.fetchEnveloped(ctx, healthPath, &health); err != nil {
		return Sample{}, err
	}
	var stats struct {
		Goroutines    int `json:"goroutines"`
		ExpiredLeases int `json:"expiredLeases"`
	}
	if err = p.fetch(ctx, statsPath, &stats); err != nil {
		return Sample{}, err
	}
	rss, err := p.rss(ctx, health.PID)
	if err != nil {
		return Sample{}, err
	}
	return Sample{
		At:            p.clock.Now().Sub(p.started),
		PID:           health.PID,
		RSSKiB:        rss,
		Goroutines:    stats.Goroutines,
		ExpiredLeases: stats.ExpiredLeases,
		DeadLetters:   health.DeadLetters,
	}, nil
}

func (p Probe) fetchEnveloped(
	ctx context.Context,
	path string,
	into any,
) error {
	return p.fetch(ctx, path, &envelope{Data: into})
}

func (p Probe) fetch(
	ctx context.Context,
	path string,
	into any,
) (
	err error,
) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, p.endpoint.URL(path), http.NoBody)
	if err != nil {
		return fmt.Errorf("probe %s: %w", path, err)
	}
	response, err := p.http.Do(request)
	if err != nil {
		return fmt.Errorf("probe %s: %w", path, err)
	}
	defer func() { err = errors.Join(err, response.Body.Close()) }()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("probe %s: status %d: %w", path, response.StatusCode, ErrProbeStatus)
	}
	if err = json.NewDecoder(response.Body).Decode(into); err != nil {
		return fmt.Errorf("probe %s: decode: %w", path, err)
	}
	return nil
}
