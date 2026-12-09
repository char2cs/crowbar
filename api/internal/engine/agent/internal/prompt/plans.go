package prompt

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type PromptPlans interface {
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

type SessionArgs interface {
	ResumeArg(
		d *mapping.AliasDescriptor,
	) (
		string,
		bool,
	)
	SessionAssignArg(
		d *mapping.AliasDescriptor,
	) (
		string,
		bool,
	)
}

type RestartPlans interface {
	SessionPinsRelay(
		d *mapping.AliasDescriptor,
	) bool
	RestartRequired(
		d *mapping.AliasDescriptor,
		launched model.Selection,
		desired model.Selection,
	) bool
}
