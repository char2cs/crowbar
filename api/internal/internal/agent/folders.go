package agent

import (
	"github.com/char2cs/crowbar/api/internal/internal/stack"

	folderagent "github.com/char2cs/crowbar/api/internal/app/repository/folder/agent"
	engineagent "github.com/char2cs/crowbar/api/internal/engine/agent"
)

func agentFolders(
	in stack.Layers,
	ports *engineagent.Ports,
) {
	repo := in.Repos.Folder
	placement := folderagent.NewPlacement(repo)
	ports.Placement = placement
	ports.PlacementOwner = placement
	ports.PlacementTree = folderagent.NewTree(repo)
	ports.PlacementFolders = folderagent.NewRoots(in.Repos.SpaceReader)
	ports.ThreadFolders = folderagent.NewFolders(repo)
	ports.OwnedFolders = folderagent.NewOwned(repo)
}
