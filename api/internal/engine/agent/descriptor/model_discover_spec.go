package descriptor

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

type ModelDiscoverSpec = spec.ModelDiscoverSpec

const (
	ModelDiscoverAdapterJSON       = spec.ModelDiscoverAdapterJSON
	MaxModelDiscoverTimeoutMS      = spec.MaxModelDiscoverTimeoutMS
	MaxModelDiscoverMaxStdoutBytes = spec.MaxModelDiscoverMaxStdoutBytes
)
