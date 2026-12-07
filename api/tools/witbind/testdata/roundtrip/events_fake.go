//go:build roundtrip

package roundtrip

import (
	"context"

	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings"
)

type eventsFake struct{ v *Verifier }

func (f eventsFake) Emit(
	_ context.Context,
	name string,
	payload string,
) (
	bindings.Result[bindings.Unit, bindings.Error],
	error,
) {
	return replyUnit(f.v, "events.emit", []string{name, payload}, []string{"name", "{}"})
}
