package soak

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
)

var ErrRefused = errors.New("soak: the engine refused the call")

type Caller interface {
	Call(
		ctx context.Context,
		action string,
		args map[string]any,
	) (
		client.Response,
		error,
	)
}

type Transport interface {
	Resolve(
		version engine.APIVersion,
		action string,
		args map[string]any,
	) (
		binding.Request,
		error,
	)
	Do(
		ctx context.Context,
		request binding.Request,
	) (
		client.Response,
		error,
	)
}

type Bound struct {
	Transport Transport
}

func (b Bound) Call(
	ctx context.Context,
	action string,
	args map[string]any,
) (
	response client.Response,
	err error,
) {
	request, err := b.Transport.Resolve(engine.V1, action, args)
	if err != nil {
		return response, fmt.Errorf("call %s: %w", action, err)
	}
	if response, err = b.Transport.Do(ctx, request); err != nil {
		return response, fmt.Errorf("call %s: %w", action, err)
	}
	if response.Status < http.StatusOK || response.Status >= http.StatusMultipleChoices {
		return response, fmt.Errorf("call %s: status %d %s: %w", action, response.Status, response.Body, ErrRefused)
	}
	return response, nil
}
