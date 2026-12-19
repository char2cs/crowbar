package contract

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
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witnet "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/net"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const (
	malformedURL = "malformed url"
	missingHost  = "url has no host"
)

type Netimport struct {
	owner  domain.ExtensionID
	gate   *ProcessGate
	hosts  NetimportHosts
	broker *broker.Broker
}

func NewNetimport(
	owner domain.ExtensionID,
	gate *ProcessGate,
	hosts NetimportHosts,
	host *broker.Broker,
) *Netimport {
	return &Netimport{owner: owner, gate: gate, hosts: hosts, broker: host}
}

func (n *Netimport) Fetch(
	ctx context.Context,
	req witnet.Request,
) (
	result witabi.Result[witnet.Response, wittypes.Error],
	err error,
) {
	res, err := n.fetch(ctx, req)
	if err != nil {
		return brokerFailed[witnet.Response](err), nil
	}
	return succeeded(wireResponse(res)), nil
}

func (n *Netimport) fetch(
	ctx context.Context,
	req witnet.Request,
) (
	res broker.Response,
	err error,
) {
	target, err := url.Parse(req.Url)
	if err != nil {
		return broker.Response{}, model.Invalid{Reason: malformedURL}
	}
	if target.Hostname() == "" {
		return broker.Response{}, model.Invalid{Reason: missingHost}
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
	req witnet.Request,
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
