package spacehost

import (
	"github.com/char2cs/crowbar/api/internal/domain/space"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func wireSpace(
	stored space.Space,
) (
	wired wittypes.SpaceInfo,
) {
	return wittypes.SpaceInfo{Id: stored.ID, Name: stored.Name, Root: stored.Root}
}
