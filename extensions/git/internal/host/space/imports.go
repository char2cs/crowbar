package space

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/guest/handover"

	witspaces "github.com/char2cs/crowbar/extensions/guest/bindings/crowbar/extension/spaces"
	"github.com/char2cs/crowbar/extensions/guest/bindings/crowbar/extension/types"
)

type Imports struct {
	Release handover.Release
	Get     func(id string) cm.Result[witspaces.SpaceInfoShape, types.SpaceInfo, types.Error]
	List    func() cm.List[types.SpaceInfo]
}
