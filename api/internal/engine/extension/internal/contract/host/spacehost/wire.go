package spacehost

import (
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func wireSpace(
	stored space.Space,
) (
	wired runtime.SpaceInfo,
) {
	return runtime.SpaceInfo{Id: stored.ID, Name: stored.Name, Root: stored.Root}
}
