package protocol

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiclient"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apihttp"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiwire"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/connectref"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/httpclient"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/httpwire"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/jsonrpcwire"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/wsconn"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

const (
	bearerPrefix      = "Bearer "
	authorizationName = "Authorization"
	websocketHeaders  = "Sec-Websocket-"
)

func StartAPIEndpoint(
	ctx context.Context,
	d *descriptor.Descriptor,
	ep connectref.Endpoint,
	origin apiwire.ApidriverOrigin,
) (
	*APIConn,
	error,
) {
	var (
		drv *apiclient.ApidriverDriver
		err error
	)
	switch d.Runtime.API.Delivery {
	case descriptor.APIDeliveryWebsocket:
		drv, err = startWebsocket(ctx, d, ep, origin)
	case descriptor.APIDeliveryHTTP:
		drv, err = startHTTP(ctx, d, ep, origin)
	default:
		return nil, fmt.Errorf("protocol: %s: delivery %q is not dialed", d.ID, d.Runtime.API.Delivery)
	}
	if err != nil {
		return nil, err
	}
	return &APIConn{drv: drv}, nil
}

func CallOnce(
	ctx context.Context,
	d *descriptor.Descriptor,
	ep connectref.Endpoint,
	method string,
	params map[string]any,
) (
	json.RawMessage,
	error,
) {
	if d.Runtime.API.Delivery != descriptor.APIDeliveryWebsocket {
		return nil, fmt.Errorf("protocol: %s: delivery %q cannot make a one-off call", d.ID, d.Runtime.API.Delivery)
	}
	return CallApidriverOnce(ctx, d, websocketDialer(d, ep), method, params)
}

func startWebsocket(
	ctx context.Context,
	d *descriptor.Descriptor,
	ep connectref.Endpoint,
	origin apiwire.ApidriverOrigin,
) (
	*apiclient.ApidriverDriver,
	error,
) {
	reconnect := d.Runtime.API.Reconnect
	policy := apiwire.ApidriverReconnect{Max: reconnect.Max, Backoff: time.Duration(reconnect.BackoffMS) * time.Millisecond}
	return apiclient.StartApidriverDial(ctx, d, websocketDialer(d, ep), policy, origin)
}

func websocketDialer(
	d *descriptor.Descriptor,
	ep connectref.Endpoint,
) apiwire.ApidriverDial {
	api := d.Runtime.API
	resolve := func(
		ctx context.Context,
	) (
		connectref.ConnectEndpoint,
		error,
	) {
		if len(api.Connect) == 0 {
			return connectref.ConnectEndpoint{URL: api.StaticURL, Header: http.Header{}}, nil
		}
		fields := connectref.ConnectFields{
			URL: api.ConnectMap.URL, Protocols: api.ConnectMap.Protocols,
			Headers: api.ConnectMap.Headers, Credential: api.ConnectMap.Credential,
		}
		return connectref.ResolveConnect(ctx, ep.Run, ep.Argv, ep.Env, fields, allowedHeaders(api.ConnectMap.Headers))
	}
	return func(
		ctx context.Context,
	) (
		jsonrpcwire.JSONRPCTransport,
		error,
	) {
		transport, err := wsconn.DialWsconn(ctx, resolve)
		if err != nil {
			return nil, err
		}
		return transport, nil
	}
}

func allowedHeaders(
	declared map[string]string,
) (
	allowed []string,
) {
	for name := range declared {
		if !forbidden(name) {
			allowed = append(allowed, name)
		}
	}
	return allowed
}

func forbidden(name string) bool {
	canonical := http.CanonicalHeaderKey(name)
	owned := []string{
		"Host", "Cookie", "Authorization", "Proxy-Authorization", "Connection", "Upgrade", "Content-Length", "Origin",
	}
	return strings.HasPrefix(canonical, websocketHeaders) || slices.Contains(owned, canonical)
}

func startHTTP(
	ctx context.Context,
	d *descriptor.Descriptor,
	ep connectref.Endpoint,
	origin apiwire.ApidriverOrigin,
) (
	*apiclient.ApidriverDriver,
	error,
) {
	api := d.Runtime.API
	if len(api.ConnectMap.Headers) > 0 || api.ConnectMap.Protocols != "" {
		return nil, fmt.Errorf("protocol: %s: connect_map headers and protocols are for websocket delivery", d.ID)
	}
	base, bearer, err := httpTarget(ctx, d, ep)
	if err != nil {
		return nil, err
	}
	return apihttp.StartApidriverHTTP(ctx, d, httpclient.NewHTTPDriverClient(httpDriverConfig(api, base, bearer)), origin)
}

func httpDriverConfig(
	api descriptor.APISpec,
	base string,
	bearer string,
) (
	cfg httpwire.HTTPDriverConfig,
) {
	cfg = httpwire.HTTPDriverConfig{
		BaseURL: base, Requests: httpDriverRequests(api.Requests), StreamPath: api.Stream.Path, Bearer: bearer,
		MaxReconnects: api.Reconnect.Max,
	}
	if ms := api.Reconnect.BackoffMS; ms > 0 {
		cfg.Backoff = func(attempt int) time.Duration { return time.Duration(attempt*ms) * time.Millisecond }
	}
	return cfg
}

func httpDriverRequests(
	declared map[string]descriptor.RequestSpec,
) (
	requests map[string]httpwire.HTTPDriverRequest,
) {
	requests = make(map[string]httpwire.HTTPDriverRequest, len(declared))
	for name, r := range declared {
		req := httpwire.HTTPDriverRequest{Method: r.Method, Path: r.Path, Capture: r.Capture, OKStatus: r.OKStatus}
		if len(r.Body) > 0 {
			req.Body = r.Body
		}
		requests[name] = req
	}
	return requests
}

func httpTarget(
	ctx context.Context,
	d *descriptor.Descriptor,
	ep connectref.Endpoint,
) (
	base string,
	bearer string,
	err error,
) {
	api := d.Runtime.API
	if name := api.Auth.BearerEnv; name != "" {
		var ok bool
		if bearer, ok = environmentValue(ep.Env, name); !ok || bearer == "" {
			return "", "", fmt.Errorf("protocol: %s: auth.bearer_env %s is not set", d.ID, name)
		}
	}
	if len(api.Connect) == 0 {
		return api.StaticURL, bearer, nil
	}
	fields := connectref.ConnectFields{
		URL: api.ConnectMap.URL, Credential: cmp.Or(api.ConnectMap.Credential, api.Auth.BearerPath),
		Schemes: []string{"http", "https"},
	}
	found, err := connectref.ResolveConnect(ctx, ep.Run, ep.Argv, ep.Env, fields, nil)
	if err != nil {
		return "", "", err
	}
	if token, ok := strings.CutPrefix(found.Header.Get(authorizationName), bearerPrefix); ok {
		bearer = token
	}
	return found.URL, bearer, nil
}

func environmentValue(
	environ []string,
	name string,
) (
	value string,
	found bool,
) {
	prefix := name + "="
	for i := len(environ) - 1; i >= 0; i-- {
		if strings.HasPrefix(environ[i], prefix) {
			return strings.TrimPrefix(environ[i], prefix), true
		}
	}
	return "", false
}
