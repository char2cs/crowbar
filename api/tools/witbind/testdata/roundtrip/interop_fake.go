//go:build roundtrip

package roundtrip

import (
	"context"

	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings"
)

type interopFake struct{ v *Verifier }

func (f interopFake) Call(
	_ context.Context,
	iface string,
	function string,
	args string,
) (
	bindings.Result[string, bindings.Error],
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
	[]bindings.InteropEntry,
	error,
) {
	return []bindings.InteropEntry{
		{Iface: "iface", Functions: []string{"a", "b"}, Events: []string{"e"}, Provider: "p", Available: true},
		{Iface: "other", Functions: []string{}, Events: []string{}},
	}, nil
}
