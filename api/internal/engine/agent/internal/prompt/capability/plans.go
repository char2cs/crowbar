package capability

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
)

type Plans interface {
	FreshPromptSteps(
		d *mapping.AliasDescriptor,
	) (
		[]spawn.Step,
		bool,
	)
	ResumePromptSteps(
		d *mapping.AliasDescriptor,
	) (
		[]spawn.Step,
		bool,
	)
}
