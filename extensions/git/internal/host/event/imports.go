package event

import (
	witevents "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/events"
	"go.bytecodealliance.org/cm"
)

type Imports struct {
	Emit func(
		name string,
		payload witevents.JSON,
	) cm.Result[witevents.Error, struct{}, witevents.Error]
}
