//go:build roundtrip

package roundtrip

import (
	"context"

	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings"
)

type secretFake struct{ v *Verifier }

func (f secretFake) Get(
	_ context.Context,
	name string,
) (
	bindings.Result[*string, bindings.Error],
	error,
) {
	if failure, found := ErrorFor(name); found {
		return bindings.Result[*string, bindings.Error]{Err: failure, Failed: true}, nil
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
	bindings.Result[bindings.Unit, bindings.Error],
	error,
) {
	return replyUnit(f.v, "secret.set", []string{name, value}, []string{"name", "value"})
}

func (f secretFake) Delete(
	_ context.Context,
	name string,
) (
	bindings.Result[bindings.Unit, bindings.Error],
	error,
) {
	return replyUnit(f.v, "secret.delete", name, "name")
}
