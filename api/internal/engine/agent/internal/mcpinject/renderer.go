package mcpinject

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type renderer func(
	ctx context.Context,
	req Request,
	wire descriptor.MCPWireSpec,
	names []string,
) (
	Injection,
	error,
)
