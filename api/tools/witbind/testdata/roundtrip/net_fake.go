//go:build roundtrip

package roundtrip

import (
	"context"
	"math"

	rtabi "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/abi"
	rtnet "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/net"
	rttypes "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/types"
)

type netFake struct{ v *Verifier }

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
		return reply(f.v, "net.fetch-bare", req, want, empty)
	}
	want := rtnet.Request{
		Method:    "POST",
		Url:       "https://example.test/x",
		Headers:   []rtabi.Tuple2[string, string]{pair("h", "v")},
		Body:      ptr([]uint8{1}),
		TimeoutMs: ptr(uint32(5)),
	}
	created := rtnet.Response{Status: 201, Headers: []rtabi.Tuple2[string, string]{pair("h", "v")}, Body: []uint8{2, 3}}
	return reply(f.v, "net.fetch-full", req, want, created)
}
