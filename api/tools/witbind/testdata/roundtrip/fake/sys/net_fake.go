//go:build roundtrip

package sys

import (
	"context"
	"math"

	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/verify"

	rtabi "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/abi"
	rtnet "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/net"
	rttypes "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/types"
)

type netFake struct{ v *verify.Verifier }

func NewNet(v *verify.Verifier) rtnet.Host {
	return netFake{v: v}
}

func (f netFake) Fetch(
	_ context.Context,
	req rtnet.Request,
) (
	rtabi.Result[rtnet.Response, rttypes.Error],
	error,
) {
	if req.Method == "GET" {
		want := rtnet.Request{Method: "GET", Url: "https://example.test/y", Headers: []rtabi.Tuple2[string, string]{}}
		empty := rtnet.Response{Status: math.MaxUint16, Headers: []rtabi.Tuple2[string, string]{}, Body: []uint8{}}
		return verify.Reply(f.v, "net.fetch-bare", req, want, empty)
	}
	want := rtnet.Request{
		Method:    "POST",
		Url:       "https://example.test/x",
		Headers:   []rtabi.Tuple2[string, string]{verify.Pair("h", "v")},
		Body:      verify.Ptr([]uint8{1}),
		TimeoutMs: verify.Ptr(uint32(5)),
	}
	created := rtnet.Response{Status: 201, Headers: []rtabi.Tuple2[string, string]{verify.Pair("h", "v")}, Body: []uint8{2, 3}}
	return verify.Reply(f.v, "net.fetch-full", req, want, created)
}
