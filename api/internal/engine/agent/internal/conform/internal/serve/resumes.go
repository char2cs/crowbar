package serve

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type resumes struct {
	descriptor *descriptor.Descriptor
}

func NewResumes(
	d *descriptor.Descriptor,
) descriptor.Resumer {
	return resumes{descriptor: d}
}

func (r resumes) ResumeArg() (
	string,
	bool,
) {
	return spawn.ResumeArg(r.descriptor)
}

func (r resumes) RefusedResume(
	exitCode int,
	screen string,
) (
	string,
	bool,
) {
	return spawn.RefusedResume(r.descriptor, exitCode, screen)
}
