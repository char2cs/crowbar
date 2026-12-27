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

func (f eventsFake) Spread(
	_ context.Context,
	name string,
	space string,
	folders []string,
) (
	rtabi.Result[rtabi.Unit, rttypes.Error],
	error,
) {
	want := spread{Name: "name", Space: "space-1", Folders: []string{"fk", "fl"}}
	return verify.ReplyUnit(f.v, "events.spread", spread{Name: name, Space: space, Folders: folders}, want)
}
