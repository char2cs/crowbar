//go:build roundtrip

package store

import (
	"context"

	rtsecret "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/secret"
	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/fixture"
	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/verify"

	rtabi "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/abi"
	rttypes "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/types"
)

type secretFake struct{ v *verify.Verifier }

func NewSecret(v *verify.Verifier) rtsecret.Host {
	return secretFake{v: v}
}

func (f secretFake) Get(
	_ context.Context,
	name string,
) (
	rtabi.Result[*string, rttypes.Error],
	error,
) {
	if failure, found := fixture.ErrorFor(name); found {
		return rtabi.Result[*string, rttypes.Error]{Err: failure, Failed: true}, nil
	}
	if name == "absent" {
		return verify.Ok[*string](nil)
	}
	return verify.Reply(f.v, "secret.get", name, "name", verify.Ptr("v"))
}

func (f secretFake) Set(
	_ context.Context,
	name string,
	value string,
) (
	rtabi.Result[rtabi.Unit, rttypes.Error],
	error,
) {
	return verify.ReplyUnit(f.v, "secret.set", []string{name, value}, []string{"name", "value"})
}

func (f secretFake) Delete(
	_ context.Context,
	name string,
) (
	rtabi.Result[rtabi.Unit, rttypes.Error],
	error,
) {
	return verify.ReplyUnit(f.v, "secret.delete", name, "name")
}
