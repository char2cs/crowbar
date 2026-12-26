package spawn

import (
	"github.com/char2cs/crowbar/api/internal/core/binpath"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/procenv"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/provider"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnarg"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/probeexec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/runproc"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/spawnlaunch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/spawnplan"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/termscreen"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/env"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/process"
)

func APIAttachArgv(
	d *descriptor.Descriptor,
	ctx template.Values,
	extra []Step,
) (
	[]string,
	bool,
) {
	return spawnplan.APIAttachArgv(d, ctx, extra)
}

func APIServeArgv(
	d *descriptor.Descriptor,
	ctx template.Values,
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
	ctx template.Values,
) string {
	return spawnarg.Expand(text, ctx)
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
	provider.TerminalNotice,
	bool,
) {
	return termscreen.MatchTerminalNotice(d, screen)
}

func MatchTerminalPrompt(
	d *descriptor.Descriptor,
	screen string,
) (
	provider.TerminalPrompt,
	bool,
) {
	return termscreen.MatchTerminalPrompt(d, screen)
}

func NewLauncher() process.Launcher {
	return spawnlaunch.NewLauncher()
}

func NewProbeExecutor(
	bin env.BinPath,
	acquire Acquire,
	call ProbeCall,
) ProbeExecutor {
	return probeexec.NewExecutor(bin, acquire, call, newProbeRunner)
}

func newProbeRunner(options RunnerOptions) process.Probe {
	return runproc.NewRunner(options)
}

func NewRunner(
	options RunnerOptions,
) Runner {
	return runproc.NewRunner(options)
}

func Plan(
	d *descriptor.Descriptor,
	ctx template.Values,
	baseEnv []string,
	injected []string,
	extra []Step,
) (
	*spawn.Plan,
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
	return spawnplan.RefusedResume(d, exitCode, output, squeezedFind)
}

func squeezedFind(
	output string,
	needle string,
) (
	string,
	bool,
) {
	return termscreen.SqueezeScreen(output).Find(needle)
}

func ResolveExecutable(
	name string,
	environ []string,
) string {
	return procenv.ResolveExecutable(name, environ, binpath.Resolve)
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
	ctx template.Values,
) error {
	return spawnplan.WriteMCPFiles(d, ctx)
}
