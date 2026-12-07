//go:build roundtrip

package roundtrip

import (
	"context"

	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings"
)

type spacesFake struct{ v *Verifier }

func spaceList() []bindings.SpaceInfo {
	return []bindings.SpaceInfo{
		{Id: "space-1", Name: "Space", Root: "/root"},
		{Id: "space-2", Root: "/"},
	}
}

func (f spacesFake) Get(
	_ context.Context,
	id string,
) (
	bindings.Result[bindings.SpaceInfo, bindings.Error],
	error,
) {
	return reply(f.v, "spaces.get", id, "space-1", spaceList()[0])
}

func (f spacesFake) List(
	_ context.Context,
) (
	[]bindings.SpaceInfo,
	error,
) {
	return spaceList(), nil
}
