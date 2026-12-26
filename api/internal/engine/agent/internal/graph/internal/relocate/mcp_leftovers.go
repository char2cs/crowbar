package relocate

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject"
)

type mcpLeftovers struct {
	registry descriptor.Registry
	accept   func(raw []byte) bool
	home     string
}

func (m mcpLeftovers) Sweep(
	ctx context.Context,
) error {
	found, err := m.registry.List(ctx, m.accept)
	if err != nil {
		return fmt.Errorf("agent: sweep mcp config: %w", err)
	}
	swept := map[string]bool{}
	var failures []error
	for _, one := range found {
		file := one.MCPWire.File
		if file == "" || swept[file] {
			continue
		}
		swept[file] = true
		failures = append(failures, mcpinject.SweepLeftovers(m.home, file))
	}
	return errors.Join(failures...)
}
