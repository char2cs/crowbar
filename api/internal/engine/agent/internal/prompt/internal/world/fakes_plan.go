package world

import (
	corepaths "github.com/char2cs/crowbar/api/internal/core/paths"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	modelspawn "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type plans struct{}

func (plans) FreshPromptSteps(
	d *descriptor.Descriptor,
) (
	[]modelspawn.Step,
	bool,
) {
	return spawn.FreshPromptSteps(d)
}

func (plans) ResumePromptSteps(
	d *descriptor.Descriptor,
) (
	[]modelspawn.Step,
	bool,
) {
	return spawn.ResumePromptSteps(d)
}

func (plans) ResumeArg(
	d *descriptor.Descriptor,
) (
	string,
	bool,
) {
	return spawn.ResumeArg(d)
}

func (plans) SessionAssignArg(
	d *descriptor.Descriptor,
) (
	string,
	bool,
) {
	return spawn.SessionAssignArg(d)
}

func (plans) SessionPinsRelay(
	d *descriptor.Descriptor,
) bool {
	return spawn.SessionPinsRelay(d)
}

func (plans) RestartRequired(
	d *descriptor.Descriptor,
	launched selection.Selection,
	desired selection.Selection,
) bool {
	return discovery.RestartRequired(d, discovery.Selection(launched), discovery.Selection(desired))
}

type paths struct{}

func (paths) AttachmentsDir(
	crowbarHome string,
	ThreadID string,
) string {
	return corepaths.AttachmentsDir(crowbarHome, ThreadID)
}
