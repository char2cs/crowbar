package double

import (
	"context"
	"net/http"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
)

type McpEngine struct {
	Runner string
}

func (e McpEngine) Resolve(
	_ daemon.APIVersion,
	action string,
	_ map[string]any,
) (
	binding.Request,
	error,
) {
	return binding.Request{Method: "GET", Path: "/" + action}, nil
}

func (e McpEngine) Do(
	_ context.Context,
	request binding.Request,
) (
	client.Response,
	error,
) {
	if request.Path == "/home.thread.get" {
		return client.Response{Status: http.StatusOK, Body: []byte(`{"data":{"liveRunnerId":"` + e.Runner + `"}}`)}, nil
	}
	return client.Response{Status: http.StatusOK, Body: []byte(`{}`)}, nil
}
