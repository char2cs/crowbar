package pair

import (
	coreexposure "github.com/char2cs/crowbar/api/internal/core/exposure"
)

type Access interface {
	Status() coreexposure.Status
}
