//go:build roundtrip

package roundtrip

import (
	"context"

	rtabi "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/abi"
	rttypes "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/types"
)

type eventsFake struct{ v *Verifier }

func (f eventsFake) Emit(
	_ context.Context,
	name string,
	payload string,
) (
	rtabi.Result[rtabi.Unit, rttypes.Error],
	error,
) {
	return replyUnit(f.v, "events.emit", []string{name, payload}, []string{"name", "{}"})
}
