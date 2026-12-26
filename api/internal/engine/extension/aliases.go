package extension

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/admin"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/call"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/read"
)

type (
	Decision = admin.Decision
	Dispatch = call.Dispatch
	Grant    = read.Grant
	Package  = admin.Package
	Registry = read.Registry
	Space    = call.Space
)
