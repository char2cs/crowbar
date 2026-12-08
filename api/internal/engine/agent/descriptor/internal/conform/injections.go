package conform

import (
	"fmt"
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

const (
	verbPassArg   = "pass_arg"
	verbSetEnv    = "set_env"
	verbWriteFile = "write_file"
)

func injections(descriptor *spec.Descriptor) map[string]spec.InjectSteps {
	return map[string]spec.InjectSteps{
		"config_injection":      descriptor.ConfigInjection,
		"hooks_injection":       descriptor.HooksInjection,
		"mcp_injection":         descriptor.MCPInject,
		"context_inject":        descriptor.ContextInject,
		"resume_context_inject": descriptor.ResumeContextInject,
	}
}

func injectionNames(descriptor *spec.Descriptor) []string {
	return slices.Sorted(maps.Keys(injections(descriptor)))
}

func argvFields(descriptor *spec.Descriptor) []argvField {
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
) (fields []argvField) {
	for index, arg := range argv {
		fields = append(fields, argvField{path: fmt.Sprintf("%s[%d]", prefix, index), value: arg})
	}
	return fields
}

func sessionFields(session spec.SessionSpec) (fields []argvField) {
	if session.Resume != nil {
		fields = append(fields, argvField{path: "session.resume.arg", value: session.Resume.Arg})
	}
	if session.Assign != nil {
		fields = append(fields, argvField{path: "session.assign.arg", value: session.Assign.Arg})
	}
	return fields
}

func injectionFields(descriptor *spec.Descriptor) (fields []argvField) {
	all := injections(descriptor)
	for _, name := range injectionNames(descriptor) {
		for index, step := range all[name] {
			fields = append(fields, stepFields(fmt.Sprintf("%s[%d]", name, index), step)...)
		}
	}
	return fields
}

func stepFields(
	path string,
	step spec.InjectStep,
) (fields []argvField) {
	for _, key := range slices.Sorted(maps.Keys(step.Args)) {
		if value, isText := step.Args[key].(string); isText {
			fields = append(fields, argvField{path: fmt.Sprintf("%s.%s.%s", path, step.Verb, key), value: value})
		}
	}
	return fields
}

func knownVerb(verb string) bool {
	return verb == verbPassArg || verb == verbSetEnv || verb == verbWriteFile
}
