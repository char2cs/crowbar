package agent

import (
	engineagent "github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/internal/stack"
)

func agentFolders(
	in stack.Layers,
	ports *engineagent.Ports,
) {
	roles := in.Repos.Folder.Agent
	ports.Placement = roles.Placement
	ports.PlacementOwner = roles.Placement
	ports.PlacementTree = roles.Tree
	ports.PlacementFolders = roles.Roots
	ports.ThreadFolders = roles.Folders
	ports.OwnedFolders = roles.Owned
	ports.PlaceNames = roles.Names
}
