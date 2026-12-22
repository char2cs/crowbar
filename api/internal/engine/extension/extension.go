package extension

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/admin"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/call"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/read"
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

type (
	Decision = admin.Decision
	Dispatch = call.Dispatch
	Grant    = read.Grant
	Package  = admin.Package
	Registry = read.Registry
	Space    = call.Space
)
