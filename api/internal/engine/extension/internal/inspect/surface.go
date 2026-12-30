package inspect

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/call"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/read"
)

type Surface struct {
	call.Hook
	read.View
	read.Target
	read.Registry
	read.Contribution
}
