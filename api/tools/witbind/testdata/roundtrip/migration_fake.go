//go:build roundtrip

package roundtrip

import (
	"context"

	rtabi "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/abi"
	rttypes "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/types"
)

type migrationFake struct{ v *Verifier }

func (f migrationFake) Handoff(
	_ context.Context,
) (
	rtabi.Result[[]rtabi.Tuple2[string, []uint8], rttypes.Error],
	error,
) {
	return ok([]rtabi.Tuple2[string, []uint8]{{F0: "k", F1: []uint8{1, 2}}, {F0: "z", F1: []uint8{}}})
}
