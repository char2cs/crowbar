package prompt

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type Plans interface {
	FreshPromptSteps(
		d *mapping.AliasDescriptor,
	) (
		[]model.SpawnStep,
		bool,
	)
	ResumePromptSteps(
		d *mapping.AliasDescriptor,
	) (
		[]model.SpawnStep,
		bool,
	)
}
