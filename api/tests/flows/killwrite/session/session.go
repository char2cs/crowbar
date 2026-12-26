package session

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os/exec"
	"syscall"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/engine/reap"
)

const (
	killExitCode  = 137
	aliveDeadline = 5 * time.Second
	exitPath      = "/testhooks/exit"
	healthPath    = "/v1/health"
	commitKey     = "commit"
)

var ErrStatus = errors.New("killwrite: unexpected response status")

type Session struct {
	spec    engine.Spec
	process *engine.Process
	api     *client.Paired
}

func OpenSession(
	ctx context.Context,
	spec engine.Spec,
) (
	open *Session,
	err error,
) {
	open = &Session{spec: spec}
	if err = open.start(ctx); err != nil {
		return nil, err
	}
	return open, nil
}

func (s *Session) start(
	ctx context.Context,
) (
	err error,
) {
	process, err := engine.Start(ctx, s.spec)
	if err != nil {
		return fmt.Errorf("open session: %w", err)
	}
	if err = process.WaitHealthy(ctx); err != nil {
		return errors.Join(fmt.Errorf("open session: %w", err), process.Stop(ctx))
	}
	endpoint, err := client.NewEndpoint(process.Address())
	if err != nil {
		return errors.Join(fmt.Errorf("open session: %w", err), process.Stop(ctx))
	}
	s.process, s.api = process, client.Local(endpoint)
	return nil
}

func (s *Session) Restart(
	ctx context.Context,
) error {
	s.api.Close()
	return s.start(ctx)
}

func (s *Session) RestartWith(
	ctx context.Context,
	spec engine.Spec,
) error {
	s.spec = spec
	return s.Restart(ctx)
}

func (s *Session) Close(
	ctx context.Context,
) error {
	s.api.Close()
	return s.process.Stop(ctx)
}

func (s *Session) Send(
	ctx context.Context,
	method string,
	path string,
	body any,
	out any,
) (
	err error,
) {
	request := binding.Request{Method: method, Path: path}
	if body != nil {
		if request.Body, err = json.Marshal(body); err != nil {
			return fmt.Errorf("%s %s: encode: %w", method, path, err)
		}
	}
	response, err := s.api.Do(ctx, request)
	if err != nil {
		return err
	}
	if response.Status < http.StatusOK || response.Status >= http.StatusMultipleChoices {
		return fmt.Errorf("%s %s: status %d: %s: %w", method, path, response.Status, response.Body, ErrStatus)
	}
	if out == nil {
		return nil
	}
	return response.Data(out)
}

func (s *Session) Arm(
	ctx context.Context,
	commits int,
) error {
	return s.Send(ctx, http.MethodPost, exitPath, map[string]int{commitKey: commits}, nil)
}

func (s *Session) Alive(
	ctx context.Context,
) bool {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), aliveDeadline)
	defer cancel()
	return s.Send(ctx, http.MethodGet, healthPath, nil, nil) == nil
}

func (s *Session) Reap(
	ctx context.Context,
) (
	killed bool,
	err error,
) {
	err = s.process.Stop(ctx)
	if err == nil {
		return false, nil
	}
	var leftover *reap.LeftoverError
	var exit *exec.ExitError
	if errors.As(err, &leftover) {
		return false, err
	}
	if !errors.As(err, &exit) || !DiedByHook(exit) {
		return false, err
	}
	return true, nil
}

func DiedByHook(
	exit *exec.ExitError,
) bool {
	status, waited := exit.Sys().(syscall.WaitStatus)
	return exit.ExitCode() == killExitCode || (waited && status.Signal() == syscall.SIGKILL)
}
