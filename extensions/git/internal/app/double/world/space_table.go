package world

import (
	"slices"

	witspaces "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/spaces"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/host/space"
	"go.bytecodealliance.org/cm"
)

func SpaceTable(
	known []types.SpaceInfo,
	failure types.Error,
) space.Imports {
	return space.Imports{
		Get: func(id string) cm.Result[witspaces.SpaceInfoShape, types.SpaceInfo, types.Error] {
			index := slices.IndexFunc(known, func(info types.SpaceInfo) bool {
				return info.ID == id
			})
			if index < 0 {
				return cm.Err[cm.Result[witspaces.SpaceInfoShape, types.SpaceInfo, types.Error]](failure)
			}
			return cm.OK[cm.Result[witspaces.SpaceInfoShape, types.SpaceInfo, types.Error]](known[index])
		},
		List: func() cm.List[types.SpaceInfo] {
			return cm.ToList(known)
		},
	}
}
