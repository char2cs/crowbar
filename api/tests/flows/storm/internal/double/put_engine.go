package double

import (
	"context"
	"fmt"
	"net/http"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
)

type PutEngine struct {
	Value   int
	Growing bool
}

func (e *PutEngine) Resolve(
	_ daemon.APIVersion,
	action string,
	_ map[string]any,
) (
	binding.Request,
	error,
) {
	return binding.Request{Method: "PUT", Path: "/" + action}, nil
}

func (e *PutEngine) Do(
	_ context.Context,
	request binding.Request,
) (
	client.Response,
	error,
) {
	switch request.Path {
	case "/space.create":
		return client.Response{Status: http.StatusCreated, Body: []byte(`{"data":{"id":"seed"}}`)}, nil
	case "/probe":
		if !e.Growing {
			e.Value = 0
		}
		e.Value++
		return client.Response{Status: http.StatusOK, Body: []byte(`{}`)}, nil
	case "/probe.get":
		return client.Response{Status: http.StatusOK, Body: []byte(fmt.Sprintf(`{"value":%d}`, e.Value))}, nil
	}
	return client.Response{Status: http.StatusCreated, Body: []byte(`{"data":{}}`)}, nil
}
