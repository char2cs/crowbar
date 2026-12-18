package contract

import (
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

func wireSpace(
	stored space.Space,
) (
	wired wit.SpaceInfo,
) {
	return wit.SpaceInfo{Id: stored.ID, Name: stored.Name, Root: stored.Root}
}
