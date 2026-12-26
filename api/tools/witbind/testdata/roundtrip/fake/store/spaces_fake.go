//go:build roundtrip

package store

import (
	"context"

	rtspaces "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/spaces"
	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/verify"

	rtabi "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/abi"
	rttypes "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/types"
)

type spacesFake struct{ v *verify.Verifier }

func NewSpaces(v *verify.Verifier) rtspaces.Host {
	return spacesFake{v: v}
}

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
	return verify.Reply(f.v, "spaces.get", id, "space-1", spaceList()[0])
}

func (f spacesFake) List(
	_ context.Context,
) (
	[]rttypes.SpaceInfo,
	error,
) {
	return spaceList(), nil
}
