package health

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
)

const (
	UnixScheme     = "unix://"
	healthURLFmt   = "http://crowbar.local/%s/health"
	healthDialKind = "unix"
)

var (
	ErrNotUnixAddress = errors.New("engine: address is not a unix socket")
	ErrNoPoll         = errors.New("engine: health poll interval must be positive")
	ErrNoDaemonPID    = errors.New("engine: health reports no daemon pid")
)

type Health struct {
	socket  string
	version daemon.APIVersion
	poll    time.Duration
}

func NewHealth(
	address string,
	version daemon.APIVersion,
	poll time.Duration,
) (
	health Health,
	err error,
) {
	socket, isUnix := strings.CutPrefix(address, UnixScheme)
	if !isUnix || socket == "" {
		return Health{}, fmt.Errorf("new health: %q: %w", address, ErrNotUnixAddress)
	}
	if poll <= 0 {
		return Health{}, fmt.Errorf("new health: poll %v: %w", poll, ErrNoPoll)
	}
	return Health{socket: socket, version: version, poll: poll}, nil
}

func (h Health) Wait(
	ctx context.Context,
) error {
	ticker := time.NewTicker(h.poll)
	defer ticker.Stop()
	client := h.client()
	defer client.CloseIdleConnections()
	for {
		settled, outcome, probeErr := h.attempt(ctx, client)
		if settled {
			return outcome
		}
		select {
		case <-ctx.Done():
			return errors.Join(fmt.Errorf("wait healthy %s: %w", h.version, ctx.Err()), probeErr)
		case <-ticker.C:
		}
	}
}

func (h Health) attempt(
	ctx context.Context,
	client *http.Client,
) (
	settled bool,
	outcome error,
	probeErr error,
) {
	report, probeErr := h.probe(ctx, client)
	if probeErr != nil {
		return false, nil, probeErr
	}
	outcome, settled = report.Verdict()
	return settled, outcome, nil
}

func (h Health) DaemonPID(
	ctx context.Context,
) (
	pid int,
	err error,
) {
	client := h.client()
	defer client.CloseIdleConnections()
	report, err := h.probe(ctx, client)
	if err != nil {
		return 0, fmt.Errorf("daemon pid: %w", err)
	}
	if report.Data.PID <= 0 {
		return 0, fmt.Errorf("daemon pid: %w", ErrNoDaemonPID)
	}
	return report.Data.PID, nil
}

func (h Health) client() *http.Client {
	dialer := &net.Dialer{}
	return &http.Client{Transport: &http.Transport{
		DialContext: func(
			ctx context.Context,
			_ string,
			_ string,
		) (
			net.Conn,
			error,
		) {
			return dialer.DialContext(ctx, healthDialKind, h.socket)
		},
	}}
}

func (h Health) probe(
	ctx context.Context,
	client *http.Client,
) (
	report Report,
	err error,
) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf(healthURLFmt, h.version), http.NoBody)
	if err != nil {
		return report, fmt.Errorf("probe health: %w", err)
	}
	res, err := client.Do(req)
	if err != nil {
		return report, fmt.Errorf("probe health: %w", err)
	}
	defer func() { err = errors.Join(err, res.Body.Close()) }()
	if err = json.NewDecoder(res.Body).Decode(&report); err != nil {
		return report, fmt.Errorf("probe health: decode: %w", err)
	}
	return report, nil
}
