//go:build roundtrip

package roundtrip

import (
	"context"

	rtabi "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/abi"
	rttypes "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/types"
)

type spacesFake struct{ v *Verifier }

func spaceList() []rttypes.SpaceInfo {
	return []rttypes.SpaceInfo{
		{Id: "space-1", Name: "Space", Root: "/root"},
		{Id: "space-2", Root: "/"},
	}
}

func (f spacesFake) Get(
	_ context.Context,
	id string,
) (
	rtabi.Result[rttypes.SpaceInfo, rttypes.Error],
	error,
) {
	return reply(f.v, "spaces.get", id, "space-1", spaceList()[0])
}

func (f spacesFake) List(
	_ context.Context,
) (
	[]rttypes.SpaceInfo,
	error,
) {
	return spaceList(), nil
}
