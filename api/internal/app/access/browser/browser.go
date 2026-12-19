package browser

import (
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/browser"
)

func New(
	bridge workbench.Bridge,
) (
	access Access,
) {
	return bridgeAccess{bridge: bridge}
}
