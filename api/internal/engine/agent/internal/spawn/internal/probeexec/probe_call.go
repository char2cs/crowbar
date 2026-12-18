package probeexec

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type ProbeCall func(
	ctx context.Context,
	d *descriptor.Descriptor,
	endpoint ProbeEndpoint,
	method string,
	params map[string]any,
) (
	[]byte,
	error,
)
