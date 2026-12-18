package gatetest

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/gate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/filesystemhost"
)

const CapabilityReadWrite = "fs:read-write"

func (h *Harness) Files(
	grants gate.Grants,
	allocated ...string,
) (
	files *filesystemhost.Filesystem,
) {
	return filesystemhost.New(h.Gate(grants), h.Roots(allocated...), h.Broker)
}
