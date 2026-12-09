package fake

import "slices"

const unroutedRequest = "no response for "

type Net struct {
	faults    *Faults
	responses map[string]NetResponse
	requests  []NetRequest
}

func NewNet(faults *Faults) *Net {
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
	if err = n.faults.Trip(CallNetFetch); err != nil {
		return NetResponse{}, err
	}
	n.requests = append(n.requests, req)
	response, routed := n.responses[routeOf(req.Method, req.URL)]
	if !routed {
		return NetResponse{}, NewError(KindUnavailable, unroutedRequest+req.Method+" "+req.URL)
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
