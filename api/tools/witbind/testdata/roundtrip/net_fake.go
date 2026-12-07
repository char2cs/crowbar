//go:build roundtrip

package roundtrip

import (
	"context"
	"math"

	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings"
)

type netFake struct{ v *Verifier }

func (f netFake) Fetch(
	_ context.Context,
	req bindings.NetRequest,
) (
	bindings.Result[bindings.NetResponse, bindings.Error],
	error,
) {
	if req.Method == "GET" {
		want := bindings.NetRequest{Method: "GET", Url: "https://example.test/y", Headers: []bindings.Tuple2[string, string]{}}
		empty := bindings.NetResponse{Status: math.MaxUint16, Headers: []bindings.Tuple2[string, string]{}, Body: []uint8{}}
		return reply(f.v, "net.fetch-bare", req, want, empty)
	}
	want := bindings.NetRequest{
		Method:    "POST",
		Url:       "https://example.test/x",
		Headers:   []bindings.Tuple2[string, string]{pair("h", "v")},
		Body:      ptr([]uint8{1}),
		TimeoutMs: ptr(uint32(5)),
	}
	created := bindings.NetResponse{Status: 201, Headers: []bindings.Tuple2[string, string]{pair("h", "v")}, Body: []uint8{2, 3}}
	return reply(f.v, "net.fetch-full", req, want, created)
}
