package server

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject/internal/spec"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type Renderer func(
	ctx context.Context,
	req spec.Request,
	wire descriptor.MCPWireSpec,
	names []string,
) (
	spec.Injection,
	error,
)
