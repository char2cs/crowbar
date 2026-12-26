package probeexec

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type Call func(
	ctx context.Context,
	d *descriptor.Descriptor,
	endpoint Endpoint,
	method string,
	params map[string]any,
) (
	[]byte,
	error,
)
