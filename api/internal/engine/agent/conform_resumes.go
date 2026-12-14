package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type conformResumes struct {
	descriptor *descriptor.Descriptor
}

func (r conformResumes) ResumeArg() (
	string,
	bool,
) {
	return spawn.ResumeArg(r.descriptor)
}

func (r conformResumes) RefusedResume(
	exitCode int,
	screen string,
) (
	string,
	bool,
) {
	return spawn.RefusedResume(r.descriptor, exitCode, screen)
}
