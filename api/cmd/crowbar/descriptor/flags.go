package descriptor

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type descriptorFlags struct {
	asJSON bool
	isLive bool
	opts   descriptor.LiveOptions
}
