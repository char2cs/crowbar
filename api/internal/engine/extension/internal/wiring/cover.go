package wiring

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/constraintport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/ownership"
	"github.com/char2cs/crowbar/api/internal/engine/extension/wire"
)

func Cover(
	ports wire.Ports,
) constraintport.ConstraintsCover {
	return ownership.NewCover(ownership.CoverPorts{
		Paths:       ownership.NewPaths(),
		Allocations: ports.Folders.Allocations,
		Grants:      ports.Registry.Approvals.Grants(),
		Spaces:      ports.Spaces,
		Home:        ports.UserHome,
		CrowbarHome: ports.CrowbarHome,
	})
}
