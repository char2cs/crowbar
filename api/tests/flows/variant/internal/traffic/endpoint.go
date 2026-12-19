package traffic

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/client"
	domaincli "github.com/char2cs/crowbar/api/tests/flows/client/cli"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/journal"
)

type Endpoint struct {
	*journal.Log
	Status   int
	Body     string
	Result   domaincli.CLIResult
	Args     map[string]map[string]any
	Stdin    string
	Frames   map[string][]string
	Feed     []client.Frame
	Requests []binding.Request
	Sequence []string
	Replies  map[string]client.Response
}

func (e *Endpoint) Resolve(
	_ daemon.APIVersion,
	action string,
	args map[string]any,
) (
	binding.Request,
	error,
) {
	e.Mu.Lock()
	e.Args[action] = args
	e.Mu.Unlock()
	return binding.Request{Method: "POST", Path: "/" + action}, e.Record("resolve:" + action)
}

func (e *Endpoint) Do(
	_ context.Context,
	request binding.Request,
) (
	client.Response,
	error,
) {
	e.Mu.Lock()
	e.Requests = append(e.Requests, request)
	body := e.Body
	queued := len(e.Sequence) > 0
	if queued {
		body, e.Sequence = e.Sequence[0], e.Sequence[1:]
	}
	reply, scripted := e.Replies[request.Path]
	e.Mu.Unlock()
	if scripted && !queued {
		return reply, e.Record("do:" + request.Path)
	}
	return client.Response{Status: e.Status, Body: []byte(body)}, e.Record("do:" + request.Path)
}

func (e *Endpoint) ReadUntil(
	_ context.Context,
	event string,
	_ time.Time,
) (
	frame client.Frame,
	err error,
) {
	e.Mu.Lock()
	frame = client.Frame{Event: event}
	if queued := e.Frames[event]; len(queued) > 0 {
		frame.Raw = []byte(queued[0])
		e.Frames[event] = queued[1:]
	}
	e.Mu.Unlock()
	return frame, e.Record("read:" + event)
}

func (e *Endpoint) Read(
	_ context.Context,
	_ time.Time,
) (
	frame client.Frame,
	err error,
) {
	e.Mu.Lock()
	drained := len(e.Feed) == 0
	if !drained {
		frame, e.Feed = e.Feed[0], e.Feed[1:]
	}
	e.Mu.Unlock()
	err = e.Record("read:any")
	if drained {
		return client.Frame{}, errors.Join(client.ErrEventNotSeen, err)
	}
	return frame, err
}

func (e *Endpoint) Subscribe(
	scope string,
) error {
	return e.Record("subscribe:" + scope)
}

func (e *Endpoint) Reopen(
	context.Context,
) error {
	return e.Record("reopen")
}

func (e *Endpoint) Run(
	_ context.Context,
	stdin string,
	args ...string,
) (
	domaincli.CLIResult,
	error,
) {
	e.Mu.Lock()
	e.Stdin = stdin
	e.Mu.Unlock()
	return e.Result, e.Record("cli:" + strings.Join(args, " "))
}
