package session

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/fault/boot"
)

const (
	lookEvery  = 20 * time.Millisecond
	streamPath = "/v1/stream"
	spaceScope = "space:"

	kibibyte = 1 << 10

	residentColumns = 2
)

var (
	ErrStatus     = errors.New("budget: unexpected response status")
	errNoResident = errors.New("budget: the process reports no resident size")
)

type Session interface {
	Call(
		ctx context.Context,
		request binding.Request,
	) (
		client.Response,
		error,
	)
	Timed(
		ctx context.Context,
		request binding.Request,
	) (
		time.Duration,
		error,
	)
	Watch(
		ctx context.Context,
		space string,
	) (
		*client.Stream,
		error,
	)
	Resident(
		ctx context.Context,
	) (
		int64,
		error,
	)
	Close(
		ctx context.Context,
	) error
}

type session struct {
	process boot.Engine
	api     *client.Paired
	logs    string
}

func OpenSession(
	ctx context.Context,
	spec engine.Spec,
) (
	open Session,
	err error,
) {
	process, err := engine.Start(ctx, spec)
	if err != nil {
		return nil, fmt.Errorf("open session: %w", err)
	}
	if err = process.WaitHealthy(ctx); err != nil {
		return nil, errors.Join(fmt.Errorf("open session: %w", err), process.Stop(ctx))
	}
	if open, err = Attach(process.Address(), process, spec.Home.Logs); err != nil {
		return nil, errors.Join(fmt.Errorf("open session: %w", err), process.Stop(ctx))
	}
	return open, nil
}

func Attach(
	address string,
	process boot.Engine,
	logs string,
) (
	open Session,
	err error,
) {
	endpoint, err := client.NewEndpoint(address)
	if err != nil {
		return nil, fmt.Errorf("attach session: %w", err)
	}
	return &session{process: process, api: client.Local(endpoint), logs: logs}, nil
}

func (s *session) Resident(
	ctx context.Context,
) (
	bytes int64,
	err error,
) {
	return residentOf(ctx, s.process.PID())
}

func residentOf(
	ctx context.Context,
	pid int,
) (
	bytes int64,
	err error,
) {
	listed, err := exec.CommandContext(ctx, "/bin/ps", "-axo", "pid=,rss=").Output()
	if err != nil {
		return 0, fmt.Errorf("resident size of %d: %w", pid, err)
	}
	wanted := strconv.Itoa(pid)
	for line := range strings.Lines(string(listed)) {
		fields := strings.Fields(line)
		if len(fields) != residentColumns || fields[0] != wanted {
			continue
		}
		kib, parseErr := strconv.ParseInt(fields[1], 10, 64)
		if parseErr != nil {
			return 0, fmt.Errorf("resident size of %d: %w", pid, parseErr)
		}
		return kib * kibibyte, nil
	}
	return 0, fmt.Errorf("resident size of %d: %w", pid, errNoResident)
}

func (s *session) Watch(
	ctx context.Context,
	space string,
) (
	stream *client.Stream,
	err error,
) {
	stream, err = client.OpenStream(ctx, s.api, binding.Request{Path: streamPath}, filepath.Join(s.logs, "budget-"+space+".jsonl"))
	if err != nil {
		return nil, fmt.Errorf("watch space %s: %w", space, err)
	}
	if err = stream.Subscribe(spaceScope + space); err != nil {
		return nil, errors.Join(fmt.Errorf("watch space %s: %w", space, err), stream.Close())
	}
	return stream, nil
}

func (s *session) Close(
	ctx context.Context,
) error {
	s.api.Close()
	return s.process.Stop(ctx)
}

func (s *session) Call(
	ctx context.Context,
	request binding.Request,
) (
	response client.Response,
	err error,
) {
	response, err = s.api.Do(ctx, request)
	if err != nil {
		return response, err
	}
	if response.Status < http.StatusOK || response.Status >= http.StatusMultipleChoices {
		return response, fmt.Errorf("%s %s: status %d: %s: %w", request.Method, request.Path, response.Status, response.Body, ErrStatus)
	}
	return response, nil
}

func (s *session) Timed(
	ctx context.Context,
	request binding.Request,
) (
	elapsed time.Duration,
	err error,
) {
	start := time.Now()
	if _, err = s.Call(ctx, request); err != nil {
		return 0, err
	}
	return time.Since(start), nil
}

func Until(
	ctx context.Context,
	what string,
	look func(ctx context.Context) (bool, error),
) error {
	ticker := time.NewTicker(lookEvery)
	defer ticker.Stop()
	for {
		seen, err := look(ctx)
		if err != nil {
			return fmt.Errorf("await %s: %w", what, errors.Join(err, context.Cause(ctx)))
		}
		if seen {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("await %s: %w", what, context.Cause(ctx))
		case <-ticker.C:
		}
	}
}
