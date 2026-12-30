package extension

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/admin"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/call"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/read"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/seed"
)

type Extension struct {
	Action       call.Action
	Dispatch     call.Dispatch
	Tool         call.Tool
	Wait         call.Wait
	Hook         call.Hook
	Space        call.Space
	Target       read.Target
	View         read.View
	Contribution read.Contribution
	Registry     read.Registry
	Grant        read.Grant
	Display      read.Display
	Package      admin.Package
	Decision     admin.Decision
	Process      admin.Process
	Power        admin.Power
}

func Bundled() (
	carried bundle.Bundle,
	err error,
) {
	return seed.Embedded()
}
