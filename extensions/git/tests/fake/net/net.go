package net

import (
	"errors"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	"go.bytecodealliance.org/cm"

	witnet "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/net"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	hostnet "github.com/char2cs/crowbar/extensions/git/internal/host/net"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/view"
)

const unroutedRequest = "no response for "

type Net struct {
	faults    *fault.Fake
	responses map[string]Response
	requests  []Request
}

func NewNet(faults *fault.Fake) *Net {
	return &Net{faults: faults, responses: map[string]Response{}}
}

func (n *Net) Respond(
	method string,
	url string,
	response Response,
) {
	n.responses[routeOf(method, url)] = response
}

func (n *Net) Fetch(req Request) (
	response Response,
	err error,
) {
	if err = n.faults.Trip(fault.CallNetFetch); err != nil {
		return Response{}, err
	}
	n.requests = append(n.requests, req)
	response, routed := n.responses[routeOf(req.Method, req.URL)]
	if !routed {
		return Response{}, fault.NewError(fault.KindUnavailable, unroutedRequest+req.Method+" "+req.URL)
	}
	return response, nil
}

func (n *Net) Requests() []Request {
	return slices.Clone(n.requests)
}

func routeOf(
	method string,
	url string,
) string {
	return method + " " + url
}

func encodeFault(err error) types.Error {
	var failure fault.Error
	if errors.As(err, &failure) && failure.Kind == fault.KindUnavailable {
		return types.ErrorUnavailable(failure.Message)
	}
	return types.ErrorFailed(err.Error())
}

func fakeRequestOf(req witnet.Request) (mapped Request) {
	mapped = Request{Method: req.Method, URL: req.URL, TimeoutMs: req.TimeoutMs.Some()}
	for _, header := range req.Headers.Slice() {
		mapped.Headers = append(mapped.Headers, view.Pair{Key: header[0], Value: header[1]})
	}
	return mapped
}

func wireResponseOf(response Response) witnet.Response {
	var headers [][2]string
	for _, header := range response.Headers {
		headers = append(headers, [2]string{header.Key, header.Value})
	}
	return witnet.Response{Status: response.Status, Headers: cm.ToList(headers), Body: cm.ToList(response.Body)}
}

func Table(source *Net) hostnet.Imports {
	return hostnet.Imports{
		Release: handover.Free,
		Fetch: func(req witnet.Request) (
			response witnet.Response,
			failure *witnet.Error,
		) {
			fetched, err := source.Fetch(fakeRequestOf(req))
			if err != nil {
				failure := encodeFault(err)
				return witnet.Response{}, &failure
			}
			return wireResponseOf(fetched), nil
		},
	}
}
