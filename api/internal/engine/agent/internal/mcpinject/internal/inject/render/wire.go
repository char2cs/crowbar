package render

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/mcpspec"
)

type Wire func(
	ctx context.Context,
	req mcpspec.Request,
	wire descriptor.MCPWireSpec,
	names []string,
) (
	mcpspec.Injection,
	error,
)
