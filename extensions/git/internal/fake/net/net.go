package net

import (
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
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
