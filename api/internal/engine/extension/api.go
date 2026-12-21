package extension

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/admin"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/call"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/read"
)

type Extension interface {
	call.Action
	call.Dispatch
	call.Tool
	call.Wait
	call.Hook
	call.Space
	read.Target
	read.View
	read.Contribution
	read.Registry
	read.Grant
	read.Display
	admin.Package
	admin.Decision
	admin.Process
	admin.Power
}
