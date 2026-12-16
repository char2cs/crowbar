//go:build tinygo

package importset

import (
	witevents "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/events"
	"github.com/char2cs/crowbar/extensions/git/internal/host/event"
)

func eventImports() event.Imports {
	return event.Imports{
		Emit: witevents.Emit,
	}
}
