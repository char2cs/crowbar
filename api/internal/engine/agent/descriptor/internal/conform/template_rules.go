package conform

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

const (
	templateVarPattern = `\{([a-z_][a-z0-9_.]*)\}`
	permissionPrefix   = "permission."
	relayHookVariable  = "crowbar_hook"
	relayHookCommand   = "{crowbar_hook} hook "
)

func templateRules(
	doc document,
	descriptor *spec.Descriptor,
) (findings []Finding) {
	known := template.Vars()
	for _, field := range argvFields(descriptor) {
		findings = append(findings, unknownVarFindings(doc, field, known)...)
	}
	return append(findings, verbRules(doc, descriptor)...)
}

func unknownVarFindings(
	doc document,
	field argvField,
	known []string,
) (findings []Finding) {
	for _, name := range templateVars(field.value) {
		if allowedVar(name, field.value, known) {
			continue
		}
		findings = append(findings, doc.errorAt("template.unknown_var", field.path,
			fmt.Sprintf("{%s} is not a template variable Crowbar fills", name),
			"use one of: "+strings.Join(slices.Sorted(slices.Values(known)), ", ")))
	}
	return findings
}

func allowedVar(
	name string,
	value string,
	known []string,
) bool {
	if slices.Contains(known, name) || strings.HasPrefix(name, permissionPrefix) {
		return true
	}
	return name == relayHookVariable && strings.Contains(value, relayHookCommand)
}

func templateVars(value string) (names []string) {
	for _, match := range regexp.MustCompile(templateVarPattern).FindAllStringSubmatch(value, -1) {
		names = append(names, match[1])
	}
	return names
}

func hasTemplateVar(value string) bool {
	return regexp.MustCompile(templateVarPattern).MatchString(value)
}

func verbRules(
	doc document,
	descriptor *spec.Descriptor,
) (findings []Finding) {
	all := injections(descriptor)
	for _, name := range injectionNames(descriptor) {
		findings = append(findings, stepVerbFindings(doc, name, all[name])...)
	}
	return findings
}

func stepVerbFindings(
	doc document,
	name string,
	steps spec.InjectSteps,
) (findings []Finding) {
	for index, step := range steps {
		if knownVerb(step.Verb) {
			continue
		}
		findings = append(findings, doc.errorAt("inject.unknown_verb", fmt.Sprintf("%s[%d]", name, index),
			fmt.Sprintf("inject verb %q does not exist", step.Verb),
			"use pass_arg, set_env or write_file"))
	}
	return findings
}
