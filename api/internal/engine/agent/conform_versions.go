package agent

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
)

type conformVersions struct {
	descriptor *descriptor.Descriptor
}

func (v conformVersions) CheckVersion(actual string) error {
	if err := protocol.CheckVersion(v.descriptor, actual); err != nil {
		return fmt.Errorf("agent: conform version: %w", err)
	}
	return nil
}
