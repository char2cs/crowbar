package template

import (
	"fmt"
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/inject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/session"
)

const (
	VerbPassArg   = "pass_arg"
	verbSetEnv    = "set_env"
	verbWriteFile = "write_file"
)

func Injections(descriptor *spec.Descriptor) map[string]inject.Steps {
	return map[string]inject.Steps{
		"config_injection":      descriptor.ConfigInjection,
		"hooks_injection":       descriptor.HooksInjection,
		"mcp_injection":         descriptor.MCPInject,
		"context_inject":        descriptor.ContextInject,
		"resume_context_inject": descriptor.ResumeContextInject,
	}
}

func InjectionNames(descriptor *spec.Descriptor) []string {
	return slices.Sorted(maps.Keys(Injections(descriptor)))
}

func ArgvFields(descriptor *spec.Descriptor) []ArgvField {
	return slices.Concat(
		indexedFields("spawn.args", descriptor.Spawn.Args),
		indexedFields("runtime.api.serve", descriptor.Runtime.API.Serve),
		indexedFields("runtime.api.connect", descriptor.Runtime.API.Connect),
		indexedFields("runtime.api.attach", descriptor.Runtime.API.Attach),
		sessionFields(descriptor.Session),
		injectionFields(descriptor),
	)
}

func indexedFields(
	prefix string,
	argv []string,
) (fields []ArgvField) {
	for index, arg := range argv {
		fields = append(fields, ArgvField{Path: fmt.Sprintf("%s[%d]", prefix, index), Value: arg})
	}
	return fields
}

func sessionFields(declared session.Spec) (fields []ArgvField) {
	if declared.Resume != nil {
		fields = append(fields, ArgvField{Path: "session.resume.arg", Value: declared.Resume.Arg})
	}
	if declared.Assign != nil {
		fields = append(fields, ArgvField{Path: "session.assign.arg", Value: declared.Assign.Arg})
	}
	return fields
}

func injectionFields(descriptor *spec.Descriptor) (fields []ArgvField) {
	all := Injections(descriptor)
	for _, name := range InjectionNames(descriptor) {
		for index, step := range all[name] {
			fields = append(fields, stepFields(fmt.Sprintf("%s[%d]", name, index), step)...)
		}
	}
	return fields
}

func stepFields(
	path string,
	step inject.Step,
) (fields []ArgvField) {
	for _, key := range slices.Sorted(maps.Keys(step.Args)) {
		if value, isText := step.Args[key].(string); isText {
			fields = append(fields, ArgvField{Path: fmt.Sprintf("%s.%s.%s", path, step.Verb, key), Value: value})
		}
	}
	return fields
}

func knownVerb(verb string) bool {
	return verb == VerbPassArg || verb == verbSetEnv || verb == verbWriteFile
}
