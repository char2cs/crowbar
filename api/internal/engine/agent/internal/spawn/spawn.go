package spawn

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/probeexec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/procenv"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/runproc"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/runstep"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/spawnlaunch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/spawnplan"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/termscreen"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

func APIAttachArgv(
	d *descriptor.Descriptor,
	ctx model.TemplateCtx,
	extra []Step,
) (
	[]string,
	bool,
) {
	return spawnplan.APIAttachArgv(d, ctx, extra)
}

func APIServeArgv(
	d *descriptor.Descriptor,
	ctx model.TemplateCtx,
	extra []Step,
) (
	[]string,
	bool,
) {
	return spawnplan.APIServeArgv(d, ctx, extra)
}

func ClearEnv(
	environ []string,
	names []string,
) []string {
	return procenv.ClearEnv(environ, names)
}

func Expand(
	text string,
	ctx model.TemplateCtx,
) string {
	return runstep.Expand(text, ctx)
}

func FreshPromptSteps(
	d *descriptor.Descriptor,
) (
	[]Step,
	bool,
) {
	return spawnplan.FreshPromptSteps(d)
}

func MatchTerminalNotice(
	d *descriptor.Descriptor,
	screen string,
) (
	model.TerminalNotice,
	bool,
) {
	return termscreen.MatchTerminalNotice(d, screen)
}

func MatchTerminalPrompt(
	d *descriptor.Descriptor,
	screen string,
) (
	model.TerminalPrompt,
	bool,
) {
	return termscreen.MatchTerminalPrompt(d, screen)
}

func NewLauncher() port.Launcher {
	return spawnlaunch.NewLauncher()
}

func NewProbeExecutor(
	bin port.BinPath,
	acquire Acquire,
	call ProbeCall,
) *ProbeExecutor {
	return probeexec.NewProbeExecutor(bin, acquire, call)
}

func NewRunner(
	options RunnerOptions,
) *Runner {
	return runproc.NewRunner(options)
}

func Plan(
	d *descriptor.Descriptor,
	ctx model.TemplateCtx,
	baseEnv []string,
	injected []string,
	extra []Step,
) (
	*model.SpawnPlan,
	error,
) {
	return spawnplan.Plan(d, ctx, baseEnv, injected, extra)
}

func RefusedResume(
	d *descriptor.Descriptor,
	exitCode int,
	output string,
) (
	string,
	bool,
) {
	return spawnplan.RefusedResume(d, exitCode, output)
}

func ResolveExecutable(
	name string,
	environ []string,
) string {
	return procenv.ResolveExecutable(name, environ)
}

func ResumeArg(
	d *descriptor.Descriptor,
) (
	string,
	bool,
) {
	return spawnplan.ResumeArg(d)
}

func ResumePromptSteps(
	d *descriptor.Descriptor,
) (
	[]Step,
	bool,
) {
	return spawnplan.ResumePromptSteps(d)
}

func SessionAssignArg(
	d *descriptor.Descriptor,
) (
	string,
	bool,
) {
	return spawnplan.SessionAssignArg(d)
}

func SessionPinsRelay(
	d *descriptor.Descriptor,
) bool {
	return spawnplan.SessionPinsRelay(d)
}

func WriteMCPFiles(
	d *descriptor.Descriptor,
	ctx model.TemplateCtx,
) error {
	return spawnplan.WriteMCPFiles(d, ctx)
}
