package networkhost

import (
	"context"
	"maps"
	"math"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/gate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/outcome"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const (
	malformedURL = "malformed url"
	missingHost  = "url has no host"
)

type Network interface {
	Fetch(
		ctx context.Context,
		req runtime.NetRequest,
	) (
		result runtime.Result[runtime.NetResponse, runtime.Error],
		err error,
	)
}
type network struct {
	owner  domain.ExtensionID
	gate   gate.Gate
	hosts  Hosts
	broker *broker.Broker
}

func New(
	owner domain.ExtensionID,
	gate gate.Gate,
	hosts Hosts,
	host *broker.Broker,
) Network {
	return &network{owner: owner, gate: gate, hosts: hosts, broker: host}
}

func (n *network) Fetch(
	ctx context.Context,
	req runtime.NetRequest,
) (
	result runtime.Result[runtime.NetResponse, runtime.Error],
	err error,
) {
	res, err := n.fetch(ctx, req)
	if err != nil {
		return outcome.BrokerFailed[runtime.NetResponse](err), nil
	}
	return outcome.Succeeded(wireResponse(res)), nil
}

func (n *network) fetch(
	ctx context.Context,
	req runtime.NetRequest,
) (
	res broker.Response,
	err error,
) {
	target, err := url.Parse(req.Url)
	if err != nil {
		return broker.Response{}, fault.Invalid{Reason: malformedURL}
	}
	if target.Hostname() == "" {
		return broker.Response{}, fault.Invalid{Reason: missingHost}
	}
	if _, err = n.gate.Require(ctx, registry.NetCapability(target.Hostname())); err != nil {
		return broker.Response{}, err
	}
	granted, err := n.hosts.Hosts(ctx, n.owner)
	if err != nil {
		return broker.Response{}, err
	}
	return n.broker.Fetch(ctx, brokerRequest(req, granted))
}

func brokerRequest(
	req runtime.NetRequest,
	granted []string,
) (
	wired broker.Request,
) {
	wired = broker.Request{Method: req.Method, URL: req.Url, Header: http.Header{}, Hosts: granted}
	for _, pair := range req.Headers {
		wired.Header.Add(pair.F0, pair.F1)
	}
	if req.Body != nil {
		wired.Body = *req.Body
	}
	if req.TimeoutMs != nil {
		wired.Timeout = time.Duration(*req.TimeoutMs) * time.Millisecond
	}
	return wired
}

func wireResponse(
	res broker.Response,
) (
	wired runtime.NetResponse,
) {
	wired = runtime.NetResponse{Status: uint16(res.Status & math.MaxUint16), Body: res.Body}
	for _, name := range slices.Sorted(maps.Keys(res.Header)) {
		for _, value := range res.Header[name] {
			wired.Headers = append(wired.Headers, runtime.Tuple2[string, string]{F0: name, F1: value})
		}
	}
	return wired
}
