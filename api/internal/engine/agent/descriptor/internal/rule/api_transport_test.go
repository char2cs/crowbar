package rule_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func TestAPITransport_AcceptsAServeOverStdioInNDJSON(t *testing.T) {
	require.NoError(t, rule.Apply(withAPITransport(valid())))
}

func TestAPITransport_RejectsAServeThatDoesNotSayHowItIsSpokenTo(t *testing.T) {
	for name, tc := range map[string]struct {
		mutate  func(*spec.APISpec)
		wantMsg string
	}{
		"no delivery":       {func(a *spec.APISpec) { a.Delivery = "" }, "runtime.api.delivery"},
		"a socket delivery": {func(a *spec.APISpec) { a.Delivery = "unix" }, "runtime.api.delivery"},
		"no format":         {func(a *spec.APISpec) { a.Format = "" }, "runtime.api.format"},
		"a framed format":   {func(a *spec.APISpec) { a.Format = "content-length" }, "runtime.api.format"},
	} {
		t.Run(name, func(t *testing.T) {
			d := withAPITransport(valid())
			tc.mutate(&d.Runtime.API)

			err := rule.Apply(d)

			require.ErrorIs(t, err, rule.ErrInvalidDescriptor)
			assert.Contains(t, err.Error(), tc.wantMsg)
		})
	}
}

func TestAPITransport_ADescriptorWithNoServeDeclaresNone(t *testing.T) {
	d := valid()
	d.Runtime.API = spec.APISpec{Protocol: "jsonrpc2", Attach: []string{"probe", "resume", "{session_id}"}}

	require.NoError(t, rule.Apply(d))
}

func TestAPITransport_RejectsAnInvalidEndpointDelivery(t *testing.T) {
	for name, tc := range map[string]struct {
		build   func() *spec.Descriptor
		mutate  func(*spec.APISpec)
		wantMsg string
	}{
		"websocket with serve":   {func() *spec.Descriptor { return withWebsocket(valid()) }, func(a *spec.APISpec) { a.Serve = []string{"x"} }, "serve"},
		"websocket wrong format": {func() *spec.Descriptor { return withWebsocket(valid()) }, func(a *spec.APISpec) { a.Format = "ndjson" }, "runtime.api.format"},
		"websocket no endpoint": {func() *spec.Descriptor { return withWebsocket(valid()) }, func(a *spec.APISpec) {
			a.Connect, a.ConnectMap = nil, spec.ConnectMap{}
		}, "connect or static_url"},
		"websocket no url path": {func() *spec.Descriptor { return withWebsocket(valid()) }, func(a *spec.APISpec) { a.ConnectMap.URL = "" }, "connect_map.url"},
		"bad header name":       {func() *spec.Descriptor { return withWebsocket(valid()) }, func(a *spec.APISpec) { a.ConnectMap.Headers = map[string]string{"bad name": "p"} }, "headers"},
		"websocket with auth":   {func() *spec.Descriptor { return withWebsocket(valid()) }, func(a *spec.APISpec) { a.Auth.BearerEnv = "TOKEN" }, "only for delivery http"},
		"http with serve":       {func() *spec.Descriptor { return withHTTP(valid()) }, func(a *spec.APISpec) { a.Serve = []string{"x"} }, "serve"},
		"http wrong format":     {func() *spec.Descriptor { return withHTTP(valid()) }, func(a *spec.APISpec) { a.Format = "ndjson" }, "runtime.api.format"},
		"http no requests":      {func() *spec.Descriptor { return withHTTP(valid()) }, func(a *spec.APISpec) { a.Requests = nil }, "requests"},
		"http no stream":        {func() *spec.Descriptor { return withHTTP(valid()) }, func(a *spec.APISpec) { a.Stream.Path = "" }, "stream"},
		"literal bearer":        {func() *spec.Descriptor { return withHTTP(valid()) }, func(a *spec.APISpec) { a.Auth = spec.AuthSpec{BearerEnv: "sk-live-abc123"} }, "bearer_env"},
		"literal bearer path":   {func() *spec.Descriptor { return withHTTP(valid()) }, func(a *spec.APISpec) { a.Auth = spec.AuthSpec{BearerPath: "Bearer abc 123"} }, "bearer_path"},
		"both bearers":          {func() *spec.Descriptor { return withHTTP(valid()) }, func(a *spec.APISpec) { a.Auth.BearerEnv = "TOKEN" }, "pick one"},
		"unresolvable body":     {func() *spec.Descriptor { return withHTTP(valid()) }, func(a *spec.APISpec) { a.Requests["create"].Body["x"] = "{nowhere}" }, "{nowhere}"},
		"unresolvable stream":   {func() *spec.Descriptor { return withHTTP(valid()) }, func(a *spec.APISpec) { a.Stream.Path = "/{nowhere}" }, "{nowhere}"},
		"bad method":            {func() *spec.Descriptor { return withHTTP(valid()) }, func(a *spec.APISpec) { a.Requests["stop"] = spec.RequestSpec{Method: "FETCH", Path: "/s"} }, "method"},
		"relative path":         {func() *spec.Descriptor { return withHTTP(valid()) }, func(a *spec.APISpec) { a.Requests["stop"] = spec.RequestSpec{Method: "POST", Path: "s"} }, "path"},
	} {
		t.Run(name, func(t *testing.T) {
			d := tc.build()
			tc.mutate(&d.Runtime.API)

			err := rule.Apply(d)

			require.ErrorIs(t, err, rule.ErrInvalidDescriptor)
			assert.Contains(t, err.Error(), tc.wantMsg)
		})
	}
}
