//go:build roundtrip

package roundtrip

import (
	"context"

	rtabi "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/abi"
	rttypes "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/types"
)

type secretFake struct{ v *Verifier }

func (f secretFake) Get(
	_ context.Context,
	name string,
) (
	rtabi.Result[*string, rttypes.Error],
	error,
) {
	if failure, found := ErrorFor(name); found {
		return rtabi.Result[*string, rttypes.Error]{Err: failure, Failed: true}, nil
	}
	if name == "absent" {
		return ok[*string](nil)
	}
	return reply(f.v, "secret.get", name, "name", ptr("v"))
}

func (f secretFake) Set(
	_ context.Context,
	name string,
	value string,
) (
	rtabi.Result[rtabi.Unit, rttypes.Error],
	error,
) {
	return replyUnit(f.v, "secret.set", []string{name, value}, []string{"name", "value"})
}

func (f secretFake) Delete(
	_ context.Context,
	name string,
) (
	rtabi.Result[rtabi.Unit, rttypes.Error],
	error,
) {
	return replyUnit(f.v, "secret.delete", name, "name")
}
