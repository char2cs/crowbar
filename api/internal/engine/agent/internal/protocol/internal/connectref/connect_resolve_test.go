package connectref_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/connectref"

	"github.com/stretchr/testify/require"
)

func execReturning(
	out string,
	err error,
) connectref.ConnectExec {
	return func(
		_ context.Context,
		_ []string,
		_ []string,
	) (
		[]byte,
		error,
	) {
		return []byte(out), err
	}
}

func TestResolveConnect_MapsTheEndpointFromTheCommandOutput(t *testing.T) {
	fields := connectref.ConnectFields{
		URL:        "endpoint.url",
		Protocols:  "endpoint.protocols",
		Headers:    map[string]string{"X-Org": "org", "X-Other": "missing"},
		Credential: "auth.token",
	}
	const out = `{"endpoint":{"url":"wss://h/x?t=SECRET","protocols":["a","b"]},"org":"o1","auth":{"token":"SECRET"}}`
	var gotArgv, gotEnv []string
	run := func(
		_ context.Context,
		argv []string,
		env []string,
	) (
		[]byte,
		error,
	) {
		gotArgv, gotEnv = argv, env
		return []byte(out), nil
	}

	endpoint, err := connectref.ResolveConnect(t.Context(), run, []string{"tool", "connect"}, []string{"K=V"}, fields, []string{"X-Org", "X-Other"})

	require.NoError(t, err)
	require.Equal(t, "wss://h/x?t=SECRET", endpoint.URL)
	require.Equal(t, []string{"a", "b"}, endpoint.Protocols)
	require.Equal(t, "o1", endpoint.Header.Get("X-Org"))
	require.Empty(t, endpoint.Header.Values("X-Other"))
	require.Equal(t, "Bearer SECRET", endpoint.Header.Get("Authorization"))
	require.Equal(t, []string{"tool", "connect"}, gotArgv)
	require.Equal(t, []string{"K=V"}, gotEnv)
}

func TestResolveConnect_HeaderMatchIsCaseInsensitive(t *testing.T) {
	fields := connectref.ConnectFields{URL: "url", Headers: map[string]string{"x-org": "org"}}

	endpoint, err := connectref.ResolveConnect(t.Context(), execReturning(`{"url":"ws://h","org":"o1"}`, nil), []string{"tool"}, nil, fields, []string{"X-Org"})

	require.NoError(t, err)
	require.Equal(t, "o1", endpoint.Header.Get("X-Org"))
}

func TestResolveConnect_RejectsAHeaderOutsideTheAllowlist(t *testing.T) {
	fields := connectref.ConnectFields{URL: "url", Headers: map[string]string{"Cookie": "c"}}

	_, err := connectref.ResolveConnect(t.Context(), execReturning(`{"url":"wss://h","c":"v"}`, nil), []string{"tool"}, nil, fields, []string{"X-Org"})

	require.ErrorContains(t, err, "Cookie")
}

func TestResolveConnect_SchemesDefaultToWebSocketAndCanBeOverridden(t *testing.T) {
	tests := []struct {
		name    string
		schemes []string
		url     string
		wantURL string
	}{
		{name: "ws by default", url: "ws://h", wantURL: "ws://h"},
		{name: "wss by default", url: "wss://h", wantURL: "wss://h"},
		{name: "http is not a default scheme", url: "http://h"},
		{name: "declared schemes replace the defaults", schemes: []string{"http"}, url: "http://h", wantURL: "http://h"},
		{name: "declared schemes exclude websocket", schemes: []string{"http"}, url: "ws://h"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assertConnectURL(t, tc.schemes, tc.url, tc.wantURL)
		})
	}
}

func assertConnectURL(
	t *testing.T,
	schemes []string,
	url string,
	wantURL string,
) {
	t.Helper()
	fields := connectref.ConnectFields{URL: "url", Schemes: schemes}

	endpoint, err := connectref.ResolveConnect(t.Context(), execReturning(`{"url":"`+url+`"}`, nil), []string{"tool"}, nil, fields, nil)

	if wantURL == "" {
		require.Error(t, err)
		return
	}
	require.NoError(t, err)
	require.Equal(t, wantURL, endpoint.URL)
}

func TestResolveConnect_AnEmptyArgvNamesTheErrorsConnect(t *testing.T) {
	_, err := connectref.ResolveConnect(t.Context(), execReturning(`{}`, nil), nil, nil, connectref.ConnectFields{URL: "url"}, nil)

	require.ErrorContains(t, err, "connect: connect:")
}

func TestResolveConnect_ErrorsNameTheCommandAndFieldNeverValues(t *testing.T) {
	fields := connectref.ConnectFields{URL: "url", Credential: "tok", Protocols: "protos"}
	tests := []struct {
		name    string
		out     string
		execErr error
		want    string
	}{
		{name: "missing url", out: `{"tok":"SECRET"}`, want: "url"},
		{name: "non-string url", out: `{"url":["SECRET"]}`, want: "url"},
		{name: "bad credential", out: `{"url":"wss://h","tok":{"x":"SECRET"}}`, want: "tok"},
		{name: "empty credential", out: `{"url":"wss://h","tok":""}`, want: "tok"},
		{name: "protocols not a list", out: `{"url":"wss://h","tok":"t","protos":"SECRET"}`, want: "protos"},
		{name: "protocols with a non-string", out: `{"url":"wss://h","tok":"t","protos":[1]}`, want: "protos"},
		{name: "malformed", out: `{"url":"SECRET"`, want: "decode"},
		{name: "two objects", out: `{"url":"wss://h"}{"url":"SECRET"}`, want: "one"},
		{name: "not an object", out: `"SECRET"`, want: "decode"},
		{name: "exec failure", execErr: errors.New("exit 1"), want: "exit 1"},
		{name: "non-ws url", out: `{"url":"http://SECRET"}`, want: "url"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assertConnectError(t, fields, tc.out, tc.execErr, tc.want)
		})
	}
}

func assertConnectError(
	t *testing.T,
	fields connectref.ConnectFields,
	out string,
	execErr error,
	want string,
) {
	t.Helper()

	_, err := connectref.ResolveConnect(t.Context(), execReturning(out, execErr), []string{"mytool", "connect"}, nil, fields, nil)

	require.Error(t, err)
	require.Contains(t, err.Error(), "mytool")
	require.Contains(t, err.Error(), want)
	require.NotContains(t, err.Error(), "SECRET")
}
