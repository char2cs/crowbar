//go:build roundtrip

package contract

import (
	"context"

	rtevents "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/events"
	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/verify"

	rtabi "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/abi"
	rttypes "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/types"
)

type eventsFake struct{ v *verify.Verifier }

func NewEvents(v *verify.Verifier) rtevents.Host {
	return eventsFake{v: v}
}

func (f eventsFake) Emit(
	_ context.Context,
	name string,
	payload string,
) (
	rtabi.Result[rtabi.Unit, rttypes.Error],
	error,
) {
	return verify.ReplyUnit(f.v, "events.emit", []string{name, payload}, []string{"name", "{}"})
}
