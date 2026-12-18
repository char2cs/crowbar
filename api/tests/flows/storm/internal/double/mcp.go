package double

import (
	"context"
	"net/http"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
)

type McpEngine struct{}

func (McpEngine) Resolve(
	_ engine.APIVersion,
	action string,
	_ map[string]any,
) (
	binding.Request,
	error,
) {
	return binding.Request{Method: "GET", Path: "/" + action}, nil
}

func (McpEngine) Do(
	_ context.Context,
	request binding.Request,
) (
	client.Response,
	error,
) {
	switch request.Path {
	case "/home.thread.get":
		return client.Response{Status: http.StatusOK, Body: []byte(`{"data":{"liveRunnerId":"seg-1"}}`)}, nil
	}
	return client.Response{Status: http.StatusOK, Body: []byte(`{}`)}, nil
}
