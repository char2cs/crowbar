//go:build roundtrip

package roundtrip

import (
	"context"

	rtabi "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/abi"
	rtinterop "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/interop"
	rttypes "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/types"
)

type interopFake struct{ v *Verifier }

func (f interopFake) Call(
	_ context.Context,
	iface string,
	function string,
	args string,
) (
	rtabi.Result[string, rttypes.Error],
	error,
) {
	return reply(f.v, "interop.call", []string{iface, function, args}, []string{"iface", "fn", "{}"}, `{"r":1}`)
}

func (f interopFake) Available(
	_ context.Context,
	iface string,
) (
	bool,
	error,
) {
	return iface == "iface", nil
}

func (f interopFake) Catalogue(
	_ context.Context,
) (
	[]rtinterop.Entry,
	error,
) {
	return []rtinterop.Entry{
		{Iface: "iface", Functions: []string{"a", "b"}, Events: []string{"e"}, Provider: "p", Available: true},
		{Iface: "other", Functions: []string{}, Events: []string{}},
	}, nil
}
