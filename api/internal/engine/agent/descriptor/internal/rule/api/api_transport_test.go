package api_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/api"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/wire"
)

func TestAPITransport_AcceptsAServeOverStdioInNDJSON(t *testing.T) {
	require.NoError(t, rule.Apply(withAPITransport(valid())))
}

func TestAPITransport_RejectsAServeThatDoesNotSayHowItIsSpokenTo(t *testing.T) {
	for name, tc := range map[string]struct {
		mutate  func(*api.Spec)
		wantMsg string
	}{
		"no delivery":       {func(a *api.Spec) { a.Delivery = "" }, "runtime.api.delivery"},
		"a socket delivery": {func(a *api.Spec) { a.Delivery = "unix" }, "runtime.api.delivery"},
		"no format":         {func(a *api.Spec) { a.Format = "" }, "runtime.api.format"},
		"a framed format":   {func(a *api.Spec) { a.Format = "content-length" }, "runtime.api.format"},
	} {
		t.Run(name, func(t *testing.T) {
			d := withAPITransport(valid())
			tc.mutate(&d.Runtime.API)

			err := rule.Apply(d)

			require.ErrorIs(t, err, text.ErrInvalidDescriptor)
			assert.Contains(t, err.Error(), tc.wantMsg)
		})
	}
}

func TestAPITransport_ADescriptorWithNoServeDeclaresNone(t *testing.T) {
	d := valid()
	d.Runtime.API = api.Spec{Protocol: "jsonrpc2", Attach: []string{"probe", "resume", "{session_id}"}}

	require.NoError(t, rule.Apply(d))
}

func TestAPITransport_RejectsAnInvalidEndpointDelivery(t *testing.T) {
	for name, tc := range map[string]struct {
		build   func() *spec.Descriptor
		mutate  func(*api.Spec)
		wantMsg string
	}{
		"websocket with serve":   {func() *spec.Descriptor { return withWebsocket(valid()) }, func(a *api.Spec) { a.Serve = []string{"x"} }, "serve"},
		"websocket wrong format": {func() *spec.Descriptor { return withWebsocket(valid()) }, func(a *api.Spec) { a.Format = "ndjson" }, "runtime.api.format"},
		"websocket no endpoint": {func() *spec.Descriptor { return withWebsocket(valid()) }, func(a *api.Spec) {
			a.Connect, a.ConnectMap = nil, wire.ConnectMap{}
		}, "connect or static_url"},
		"websocket no url path": {func() *spec.Descriptor { return withWebsocket(valid()) }, func(a *api.Spec) { a.ConnectMap.URL = "" }, "connect_map.url"},
		"bad header name":       {func() *spec.Descriptor { return withWebsocket(valid()) }, func(a *api.Spec) { a.ConnectMap.Headers = map[string]string{"bad name": "p"} }, "headers"},
		"websocket with auth":   {func() *spec.Descriptor { return withWebsocket(valid()) }, func(a *api.Spec) { a.Auth.BearerEnv = "TOKEN" }, "only for delivery http"},
		"http with serve":       {func() *spec.Descriptor { return withHTTP(valid()) }, func(a *api.Spec) { a.Serve = []string{"x"} }, "serve"},
		"http wrong format":     {func() *spec.Descriptor { return withHTTP(valid()) }, func(a *api.Spec) { a.Format = "ndjson" }, "runtime.api.format"},
		"http no requests":      {func() *spec.Descriptor { return withHTTP(valid()) }, func(a *api.Spec) { a.Requests = nil }, "requests"},
		"http no stream":        {func() *spec.Descriptor { return withHTTP(valid()) }, func(a *api.Spec) { a.Stream.Path = "" }, "stream"},
		"literal bearer":        {func() *spec.Descriptor { return withHTTP(valid()) }, func(a *api.Spec) { a.Auth = api.AuthSpec{BearerEnv: "sk-live-abc123"} }, "bearer_env"},
		"literal bearer path":   {func() *spec.Descriptor { return withHTTP(valid()) }, func(a *api.Spec) { a.Auth = api.AuthSpec{BearerPath: "Bearer abc 123"} }, "bearer_path"},
		"both bearers":          {func() *spec.Descriptor { return withHTTP(valid()) }, func(a *api.Spec) { a.Auth.BearerEnv = "TOKEN" }, "pick one"},
		"unresolvable body":     {func() *spec.Descriptor { return withHTTP(valid()) }, func(a *api.Spec) { a.Requests["create"].Body["x"] = "{nowhere}" }, "{nowhere}"},
		"unresolvable stream":   {func() *spec.Descriptor { return withHTTP(valid()) }, func(a *api.Spec) { a.Stream.Path = "/{nowhere}" }, "{nowhere}"},
		"bad method":            {func() *spec.Descriptor { return withHTTP(valid()) }, func(a *api.Spec) { a.Requests["stop"] = api.RequestSpec{Method: "FETCH", Path: "/s"} }, "method"},
		"relative path":         {func() *spec.Descriptor { return withHTTP(valid()) }, func(a *api.Spec) { a.Requests["stop"] = api.RequestSpec{Method: "POST", Path: "s"} }, "path"},
	} {
		t.Run(name, func(t *testing.T) {
			d := tc.build()
			tc.mutate(&d.Runtime.API)

			err := rule.Apply(d)

			require.ErrorIs(t, err, text.ErrInvalidDescriptor)
			assert.Contains(t, err.Error(), tc.wantMsg)
		})
	}
}

func withAPITransport(d *spec.Descriptor) *spec.Descriptor {
	d.Runtime.Transport = "api"
	d.Runtime.API = api.Spec{
		Protocol: "jsonrpc2", Delivery: api.DeliveryStdio, Format: api.FormatNDJSON,
		Serve: []string{"probe", "app-server"},
	}
	return d
}
