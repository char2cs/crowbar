package event

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	witevents "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/events"
)

type Imports struct {
	Release handover.Release
	Emit    func(
		name string,
		payload witevents.JSON,
	) cm.Result[witevents.Error, struct{}, witevents.Error]
	Spread func(
		name string,
		spaceID string,
		folders cm.List[witevents.FolderKey],
	) cm.Result[witevents.Error, struct{}, witevents.Error]
}
