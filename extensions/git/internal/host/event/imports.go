package event

import (
	"go.bytecodealliance.org/cm"

	witevents "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/events"
)

type Imports struct {
	Emit func(
		name string,
		payload witevents.JSON,
	) cm.Result[witevents.Error, struct{}, witevents.Error]
}
