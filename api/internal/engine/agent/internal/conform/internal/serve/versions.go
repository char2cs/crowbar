package serve

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
)

type versions struct {
	descriptor *descriptor.Descriptor
}

func NewVersions(
	d *descriptor.Descriptor,
) descriptor.VersionChecker {
	return versions{descriptor: d}
}

func (v versions) CheckVersion(actual string) error {
	if err := protocol.CheckVersion(v.descriptor, actual); err != nil {
		return fmt.Errorf("agent: conform version: %w", err)
	}
	return nil
}
