//go:build roundtrip

package contract

import (
	"context"

	rtmigration "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/migration"
	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/verify"

	rtabi "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/abi"
	rttypes "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/types"
)

type migrationFake struct{ v *verify.Verifier }

func NewMigration(v *verify.Verifier) rtmigration.Host {
	return migrationFake{v: v}
}

func (f migrationFake) Handoff(
	_ context.Context,
) (
	rtabi.Result[[]rtabi.Tuple2[string, []uint8], rttypes.Error],
	error,
) {
	return verify.Ok([]rtabi.Tuple2[string, []uint8]{{F0: "k", F1: []uint8{1, 2}}, {F0: "z", F1: []uint8{}}})
}
