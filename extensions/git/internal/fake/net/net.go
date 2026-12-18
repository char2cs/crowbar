package net

import (
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
)

const unroutedRequest = "no response for "

type Net struct {
	faults    *fault.Faults
	responses map[string]NetResponse
	requests  []NetRequest
}

func NewNet(faults *fault.Faults) *Net {
	return &Net{faults: faults, responses: map[string]NetResponse{}}
}

func (n *Net) Respond(
	method string,
	url string,
	response NetResponse,
) {
	n.responses[routeOf(method, url)] = response
}

func (n *Net) Fetch(req NetRequest) (
	response NetResponse,
	err error,
) {
	if err = n.faults.Trip(fault.CallNetFetch); err != nil {
		return NetResponse{}, err
	}
	n.requests = append(n.requests, req)
	response, routed := n.responses[routeOf(req.Method, req.URL)]
	if !routed {
		return NetResponse{}, fault.NewError(fault.KindUnavailable, unroutedRequest+req.Method+" "+req.URL)
	}
	return response, nil
}

func (n *Net) Requests() []NetRequest {
	return slices.Clone(n.requests)
}

func routeOf(
	method string,
	url string,
) string {
	return method + " " + url
}
