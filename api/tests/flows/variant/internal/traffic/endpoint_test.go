package traffic_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/client"
	domaincli "github.com/char2cs/crowbar/api/tests/flows/client/cli"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/journal"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/traffic"
)

func newEndpoint() *traffic.Endpoint {
	log := &journal.Log{FailOn: map[string]error{}}
	return &traffic.Endpoint{
		Log:     log,
		Status:  200,
		Body:    `{"data":{}}`,
		Args:    map[string]map[string]any{},
		Replies: map[string]client.Response{"/scripted": {Status: 202, Body: []byte("scripted")}},
		Frames:  map[string][]string{"ready": {"one"}},
	}
}

func TestEndpointResolveRecordsTheArguments(t *testing.T) {
	e := newEndpoint()
	request, err := e.Resolve(daemon.V1, "space.list", map[string]any{"a": 1})
	require.NoError(t, err)
	require.Equal(t, binding.Request{Method: "POST", Path: "/space.list"}, request)
	require.Equal(t, map[string]any{"a": 1}, e.Args["space.list"])
	require.Equal(t, []string{"resolve:space.list"}, e.Ops())
}

func TestEndpointDoAnswers(t *testing.T) {
	tests := []struct {
		name     string
		sequence []string
		path     string
		want     client.Response
	}{
		{"default body", nil, "/other", client.Response{Status: 200, Body: []byte(`{"data":{}}`)}},
		{"scripted reply", nil, "/scripted", client.Response{Status: 202, Body: []byte("scripted")}},
		{"queued body wins over the scripted reply", []string{"queued"}, "/scripted", client.Response{Status: 200, Body: []byte("queued")}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			e := newEndpoint()
			e.Sequence = tc.sequence
			response, err := e.Do(context.Background(), binding.Request{Path: tc.path})
			require.NoError(t, err)
			require.Equal(t, tc.want, response)
			require.Len(t, e.Requests, 1)
			require.Empty(t, e.Sequence)
		})
	}
}

func TestEndpointReadUntilDeliversQueuedFramesOnce(t *testing.T) {
	e := newEndpoint()
	first, err := e.ReadUntil(context.Background(), "ready", time.Time{})
	require.NoError(t, err)
	require.Equal(t, "one", string(first.Raw))
	second, err := e.ReadUntil(context.Background(), "ready", time.Time{})
	require.NoError(t, err)
	require.Empty(t, second.Raw)
	require.Equal(t, "ready", second.Event)
}

func TestEndpointReadDrainsTheFeed(t *testing.T) {
	e := newEndpoint()
	e.Feed = []client.Frame{{Event: "a"}}
	frame, err := e.Read(context.Background(), time.Time{})
	require.NoError(t, err)
	require.Equal(t, "a", frame.Event)
	_, err = e.Read(context.Background(), time.Time{})
	require.ErrorIs(t, err, client.ErrEventNotSeen)
}

func TestEndpointRunKeepsStdinAndReturnsTheResult(t *testing.T) {
	e := newEndpoint()
	e.Result = domaincli.CLIResult{Stdout: "out"}
	result, err := e.Run(context.Background(), "in", "ext", "enable")
	require.NoError(t, err)
	require.Equal(t, "out", result.Stdout)
	require.Equal(t, "in", e.Stdin)
	require.NoError(t, e.Subscribe("scope"))
	require.NoError(t, e.Reopen(context.Background()))
	require.Equal(t, []string{"cli:ext enable", "subscribe:scope", "reopen"}, e.Ops())
}
