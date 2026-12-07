//go:build roundtrip

package roundtrip

import (
	"context"

	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings"
)

type migrationFake struct{ v *Verifier }

func (f migrationFake) Handoff(
	_ context.Context,
) (
	bindings.Result[[]bindings.Tuple2[string, []uint8], bindings.Error],
	error,
) {
	return ok([]bindings.Tuple2[string, []uint8]{{F0: "k", F1: []uint8{1, 2}}, {F0: "z", F1: []uint8{}}})
}
