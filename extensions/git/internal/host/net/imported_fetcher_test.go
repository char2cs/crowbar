package net_test

import (
	"errors"
	"reflect"
	"testing"
	"time"
	"unsafe"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	"go.bytecodealliance.org/cm"

	witnet "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/net"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/avatar"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	hostnet "github.com/char2cs/crowbar/extensions/git/internal/host/net"
	domainfault "github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/net"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/view"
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

func fakeRequestOf(req witnet.Request) (mapped net.Request) {
	mapped = net.Request{Method: req.Method, URL: req.URL, TimeoutMs: req.TimeoutMs.Some()}
	for _, header := range req.Headers.Slice() {
		mapped.Headers = append(mapped.Headers, view.Pair{Key: header[0], Value: header[1]})
	}
	return mapped
}

func wireResponseOf(response net.Response) witnet.Response {
	var headers [][2]string
	for _, header := range response.Headers {
		headers = append(headers, [2]string{header.Key, header.Value})
	}
	return witnet.Response{Status: response.Status, Headers: cm.ToList(headers), Body: cm.ToList(response.Body)}
}

func tableOf(source *net.Net) hostnet.Imports {
	return hostnet.Imports{
		Release: handover.Free,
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
		headers []view.Pair
		want    avatar.FetchResponse
	}{
		{"canonical header", []view.Pair{{Key: "Content-Type", Value: "image/png"}}, avatar.FetchResponse{Status: 200, ContentType: "image/png", Body: []byte("png")}},
		{"lower-case header", []view.Pair{{Key: "content-type", Value: "image/jpeg"}}, avatar.FetchResponse{Status: 200, ContentType: "image/jpeg", Body: []byte("png")}},
		{"no content type", []view.Pair{{Key: "etag", Value: "x"}}, avatar.FetchResponse{Status: 200, Body: []byte("png")}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := net.NewNet(domainfault.NewFaults())
			source.Respond("GET", "https://avatars.githubusercontent.com/u/1", net.Response{Status: 200, Headers: tc.headers, Body: []byte("png")})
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
			source.Respond("GET", "https://x.test/a", net.Response{Status: 204})
			_, err := hostnet.New(tableOf(source)).Fetch(avatar.FetchRequest{URL: "https://x.test/a", Timeout: tc.timeout})
			requireEqual(t, err, nil)
			requireEqual(t, source.Requests(), []net.Request{{Method: "GET", URL: "https://x.test/a", TimeoutMs: tc.want}})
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

func TestFetchReleasesEveryHostBufferOnce(t *testing.T) {
	freed := released{}
	fetcher := hostnet.New(hostnet.Imports{
		Release: freed.release,
		Fetch: func(witnet.Request) (
			witnet.Response,
			*witnet.Error,
		) {
			headers := [][2]string{{handed("content-type"), handed("image/png")}}
			return witnet.Response{Status: 200, Headers: cm.ToList(headers), Body: cm.ToList([]byte("body"))}, nil
		},
	})
	got, err := fetcher.Fetch(avatar.FetchRequest{URL: "https://example.invalid/a"})
	answered := got.ContentType == "image/png" && string(got.Body) == "body"
	if err != nil || !answered {
		t.Fatalf("got %+v, %v", got, err)
	}
	freed.requireOnce(t, 4)
}

type released map[unsafe.Pointer]int

func (r released) release(held unsafe.Pointer) {
	r[held]++
}

func (r released) requireOnce(
	t *testing.T,
	want int,
) {
	t.Helper()
	if len(r) != want {
		t.Fatalf("released %d buffers, want %d", len(r), want)
	}
	for _, times := range r {
		if times != 1 {
			t.Fatalf("a buffer was released %d times", times)
		}
	}
}

func handed(text string) string {
	return string([]byte(text))
}
