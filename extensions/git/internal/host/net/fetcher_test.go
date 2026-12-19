package net_test

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"go.bytecodealliance.org/cm"

	witnet "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/net"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	domainfault "github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/net"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/pair"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/avatar"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	hostnet "github.com/char2cs/crowbar/extensions/git/internal/host/net"
)

func requireEqual[T any](
	t *testing.T,
	got T,
	want T,
) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func encodeFault(err error) types.Error {
	var fault domainfault.Error
	if errors.As(err, &fault) && fault.Kind == domainfault.KindUnavailable {
		return types.ErrorUnavailable(fault.Message)
	}
	return types.ErrorFailed(err.Error())
}

func fakeRequestOf(req witnet.Request) (mapped net.NetRequest) {
	mapped = net.NetRequest{Method: req.Method, URL: req.URL, TimeoutMs: req.TimeoutMs.Some()}
	for _, header := range req.Headers.Slice() {
		mapped.Headers = append(mapped.Headers, pair.Pair{Key: header[0], Value: header[1]})
	}
	return mapped
}

func wireResponseOf(response net.NetResponse) witnet.Response {
	var headers [][2]string
	for _, header := range response.Headers {
		headers = append(headers, [2]string{header.Key, header.Value})
	}
	return witnet.Response{Status: response.Status, Headers: cm.ToList(headers), Body: cm.ToList(response.Body)}
}

func tableOf(source *net.Net) hostnet.Imports {
	return hostnet.Imports{
		Fetch: func(req witnet.Request) (
			response witnet.Response,
			failure *witnet.Error,
		) {
			fetched, err := source.Fetch(fakeRequestOf(req))
			if err != nil {
				fault := encodeFault(err)
				return witnet.Response{}, &fault
			}
			return wireResponseOf(fetched), nil
		},
	}
}

func TestFetchReturnsStatusContentTypeAndBody(t *testing.T) {
	cases := []struct {
		name    string
		headers []pair.Pair
		want    avatar.FetchResponse
	}{
		{"canonical header", []pair.Pair{{Key: "Content-Type", Value: "image/png"}}, avatar.FetchResponse{Status: 200, ContentType: "image/png", Body: []byte("png")}},
		{"lower-case header", []pair.Pair{{Key: "content-type", Value: "image/jpeg"}}, avatar.FetchResponse{Status: 200, ContentType: "image/jpeg", Body: []byte("png")}},
		{"no content type", []pair.Pair{{Key: "etag", Value: "x"}}, avatar.FetchResponse{Status: 200, Body: []byte("png")}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := net.NewNet(domainfault.NewFaults())
			source.Respond("GET", "https://avatars.githubusercontent.com/u/1", net.NetResponse{Status: 200, Headers: tc.headers, Body: []byte("png")})
			got, err := hostnet.New(tableOf(source)).Fetch(avatar.FetchRequest{URL: "https://avatars.githubusercontent.com/u/1"})
			requireEqual(t, err, nil)
			requireEqual(t, got, tc.want)
		})
	}
}

func TestFetchSendsAGetWithTheTimeoutInMilliseconds(t *testing.T) {
	cases := []struct {
		name    string
		timeout time.Duration
		want    *uint32
	}{
		{"none", 0, nil},
		{"ten seconds", 10 * time.Second, millis(10000)},
		{"sub millisecond rounds down", time.Microsecond, millis(0)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := net.NewNet(domainfault.NewFaults())
			source.Respond("GET", "https://x.test/a", net.NetResponse{Status: 204})
			_, err := hostnet.New(tableOf(source)).Fetch(avatar.FetchRequest{URL: "https://x.test/a", Timeout: tc.timeout})
			requireEqual(t, err, nil)
			requireEqual(t, source.Requests(), []net.NetRequest{{Method: "GET", URL: "https://x.test/a", TimeoutMs: tc.want}})
		})
	}
}

func TestFetchSurfacesHostFailures(t *testing.T) {
	source := net.NewNet(domainfault.NewFaults())
	_, err := hostnet.New(tableOf(source)).Fetch(avatar.FetchRequest{URL: "https://unrouted.test/"})
	var failure problem.Error
	requireEqual(t, errors.As(err, &failure), true)
	requireEqual(t, failure.Kind, problem.KindUnavailable)
}

func millis(value uint32) *uint32 {
	return &value
}
