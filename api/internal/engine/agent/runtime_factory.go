package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/conform"
)

func NewRuntimeFactory() descriptor.RuntimeFactory {
	return conform.NewRuntimeFactory()
}
