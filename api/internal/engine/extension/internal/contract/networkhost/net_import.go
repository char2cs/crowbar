package networkhost

import (
	"context"
	"maps"
	"math"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/processgate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/witresult"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/fetch"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witnet "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/net"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const (
	malformedURL = "malformed url"
	missingHost  = "url has no host"
)

type netImport struct {
	owner  extension.ID
	gate   processgate.Requirer
	hosts  NetimportHosts
	broker broker.Broker
}

func New(
	owner extension.ID,
	gate processgate.Requirer,
	hosts NetimportHosts,
	host broker.Broker,
) witnet.Host {
	return &netImport{owner: owner, gate: gate, hosts: hosts, broker: host}
}

func (n *netImport) Fetch(
	ctx context.Context,
	req witnet.Request,
) (
	result witabi.Result[witnet.Response, wittypes.Error],
	err error,
) {
	res, err := n.fetch(ctx, req)
	if err != nil {
		return witresult.BrokerFailed[witnet.Response](err), nil
	}
	return witresult.Succeeded(wireResponse(res)), nil
}

func (n *netImport) fetch(
	ctx context.Context,
	req witnet.Request,
) (
	res fetch.Response,
	err error,
) {
	target, err := url.Parse(req.Url)
	if err != nil {
		return fetch.Response{}, fault.Invalid{Reason: malformedURL}
	}
	if target.Hostname() == "" {
		return fetch.Response{}, fault.Invalid{Reason: missingHost}
	}
	if _, err = n.gate.Require(ctx, registry.NetCapability(target.Hostname()), registry.NetAnyCapability); err != nil {
		return fetch.Response{}, err
	}
	granted, err := n.hosts.Hosts(ctx, n.owner)
	if err != nil {
		return fetch.Response{}, err
	}
	return n.broker.Fetcher.Fetch(ctx, brokerRequest(req, granted))
}

func brokerRequest(
	req witnet.Request,
	granted []string,
) (
	wired fetch.Request,
) {
	wired = fetch.Request{Method: req.Method, URL: req.Url, Header: http.Header{}, Hosts: granted}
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
	res fetch.Response,
) (
	wired witnet.Response,
) {
	wired = witnet.Response{Status: uint16(res.Status & math.MaxUint16), Body: res.Body}
	for _, name := range slices.Sorted(maps.Keys(res.Header)) {
		for _, value := range res.Header[name] {
			wired.Headers = append(wired.Headers, witabi.Tuple2[string, string]{F0: name, F1: value})
		}
	}
	return wired
}
