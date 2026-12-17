package conform

import (
	"fmt"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/core/svgicon"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

const (
	hookCurlStart     = "{hook_curl} "
	envNamePattern    = `^[A-Za-z_][A-Za-z0-9_]*$`
	shellSyntaxMarker = "\\$\\(|`|\\$\\{"
	pathRuntimeServe  = "runtime.api.serve[0]"
	pathRuntimeConn   = "runtime.api.connect[0]"
	pathRuntimeAttach = "runtime.api.attach[0]"
)

func hookCommandVars() []string {
	return []string{"segid", "provider", "scope_flags", "hook_curl", "hook_url"}
}

func isShell(command string) bool {
	shells := []string{"sh", "bash", "zsh", "dash", "ksh", "fish", "cmd", "cmd.exe", "powershell", "pwsh"}
	return slices.Contains(shells, filepath.Base(command))
}

func safetyRules(
	doc document,
	descriptor *spec.Descriptor,
	icons *svgicon.Validator,
) []Finding {
	return slices.Concat(
		iconRules(doc, descriptor, icons),
		shellCommandRules(doc, descriptor),
		argvSafetyRules(doc, descriptor),
		envRules(doc, descriptor),
		versionRules(doc, descriptor),
	)
}

func iconRules(
	doc document,
	descriptor *spec.Descriptor,
	icons *svgicon.Validator,
) []Finding {
	if descriptor.Icon == "" {
		return nil
	}
	err := icons.Validate(descriptor.Icon)
	if err == nil {
		return nil
	}
	return []Finding{doc.warningAt("icon.unsafe", "icon", err.Error(),
		"use plain SVG shapes and gradients: no script, event handlers, external references or CSS functions; until then the provider has no icon")}
}

func shellCommandRules(
	doc document,
	descriptor *spec.Descriptor,
) (findings []Finding) {
	commands := commandPaths(descriptor)
	severity, reason := SeverityWarning, "a shell as the CLI runs whatever its script says"
	if interpolatesArgv(descriptor) {
		severity, reason = SeverityError, "a shell as the CLI would interpret the values Crowbar passes it"
	}
	for _, path := range slices.Sorted(maps.Keys(commands)) {
		if isShell(commands[path]) {
			findings = append(findings, doc.finding(severity, "argv.shell", path,
				fmt.Sprintf("%q is a shell: %s", commands[path], reason), "name the provider's own CLI binary"))
		}
	}
	return findings
}

func commandPaths(descriptor *spec.Descriptor) (commands map[string]string) {
	commands = map[string]string{"spawn.cmd": descriptor.Spawn.Cmd}
	api := descriptor.Runtime.API
	addFirst(commands, pathRuntimeServe, api.Serve)
	addFirst(commands, pathRuntimeConn, api.Connect)
	addFirst(commands, pathRuntimeAttach, api.Attach)
	return commands
}

func addFirst(
	commands map[string]string,
	path string,
	argv []string,
) {
	if len(argv) > 0 {
		commands[path] = argv[0]
	}
}

func interpolatesArgv(descriptor *spec.Descriptor) bool {
	if slices.ContainsFunc(descriptor.Spawn.Args, hasTemplateVar) {
		return true
	}
	for _, steps := range injections(descriptor) {
		if slices.ContainsFunc(steps, passesTemplatedArg) {
			return true
		}
	}
	return false
}

func passesTemplatedArg(step spec.InjectStep) bool {
	if step.Verb != verbPassArg {
		return false
	}
	for _, value := range step.Args {
		if text, isText := value.(string); isText && hasTemplateVar(text) {
			return true
		}
	}
	return false
}

func argvSafetyRules(
	doc document,
	descriptor *spec.Descriptor,
) (findings []Finding) {
	for _, field := range argvFields(descriptor) {
		findings = append(findings, hookPlaceholderRules(doc, field)...)
		findings = append(findings, argvTextRules(doc, field)...)
	}
	return findings
}

func argvTextRules(
	doc document,
	field argvField,
) (findings []Finding) {
	if strings.Contains(field.value, relayHookCommand) {
		findings = append(findings, doc.errorAt("hooks.relay_retired", field.path,
			"the `{crowbar_hook} hook` relay is retired: these hooks would reach nothing",
			"post hooks to {hook_url}/<event> (HTTP) or through {hook_curl}"))
	}
	if regexp.MustCompile(shellSyntaxMarker).MatchString(field.value) {
		findings = append(findings, doc.warningAt("argv.shell_syntax", field.path,
			"shell syntax in an argv is passed to the CLI literally, never expanded",
			"use a template variable instead of shell expansion"))
	}
	return findings
}

func hookPlaceholderRules(
	doc document,
	field argvField,
) (findings []Finding) {
	for _, command := range hookCommands(field.value) {
		findings = append(findings, commandPlaceholderFindings(doc, field.path, command)...)
	}
	return findings
}

func commandPlaceholderFindings(
	doc document,
	path string,
	command string,
) (findings []Finding) {
	for _, name := range templateVars(command) {
		if slices.Contains(hookCommandVars(), name) {
			continue
		}
		findings = append(findings, doc.errorAt("hooks.unsafe_placeholder", path,
			fmt.Sprintf("{%s} in a hook command would be interpreted by the CLI's shell", name),
			"a hook command may only use "+strings.Join(hookCommandVars(), ", ")))
	}
	return findings
}

func hookCommands(text string) (commands []string) {
	for {
		start := firstHookCommand(text)
		if start < 0 {
			return commands
		}
		text = text[start:]
		end := strings.IndexByte(text, '"')
		if end < 0 {
			end = len(text)
		}
		commands = append(commands, text[:end])
		text = text[end:]
	}
}

func firstHookCommand(text string) int {
	return strings.Index(text, hookCurlStart)
}

func envRules(
	doc document,
	descriptor *spec.Descriptor,
) (findings []Finding) {
	valid := regexp.MustCompile(envNamePattern)
	for index, name := range descriptor.Spawn.Env.Clear {
		if valid.MatchString(name) {
			continue
		}
		findings = append(findings, doc.errorAt("env.name", fmt.Sprintf("spawn.env.clear[%d]", index),
			fmt.Sprintf("%q is not an environment variable name", name),
			"use letters, digits and underscores"))
	}
	return findings
}
