package exposure

import (
	coreexposure "github.com/char2cs/crowbar/api/internal/core/exposure"
)

type Access interface {
	Status() coreexposure.Status
	Enable(address string) (coreexposure.Status, error)
	Disable() (coreexposure.Status, error)
}
