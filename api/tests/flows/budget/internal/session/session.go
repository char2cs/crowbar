package session

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
)

var ErrStatus = errors.New("budget: unexpected response status")

type session struct {
	process *engine.Process
	api     *client.Paired
}

func OpenSession(
	ctx context.Context,
	spec engine.Spec,
) (
	open *session,
	err error,
) {
	process, err := engine.Start(ctx, spec)
	if err != nil {
		return nil, fmt.Errorf("open session: %w", err)
	}
	if err = process.WaitHealthy(ctx); err != nil {
		return nil, errors.Join(fmt.Errorf("open session: %w", err), process.Stop(ctx))
	}
	endpoint, err := client.NewEndpoint(process.Address())
	if err != nil {
		return nil, errors.Join(fmt.Errorf("open session: %w", err), process.Stop(ctx))
	}
	return &session{process: process, api: client.Local(endpoint)}, nil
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
		return response, fmt.Errorf("%s %s: status %d: %w", request.Method, request.Path, response.Status, ErrStatus)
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
