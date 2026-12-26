package template

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/document"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/report"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/inject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"
)

const (
	templateVarPattern = `\{([a-z_][a-z0-9_.]*)\}`
	permissionPrefix   = "permission."
	relayHookVariable  = "crowbar_hook"
	RelayHookCommand   = "{crowbar_hook} hook "
)

func Rules(
	doc document.YAML,
	descriptor *spec.Descriptor,
) (findings []report.Finding) {
	known := template.Vars()
	for _, field := range ArgvFields(descriptor) {
		findings = append(findings, unknownVarFindings(doc, field, known)...)
	}
	return append(findings, verbRules(doc, descriptor)...)
}

func unknownVarFindings(
	doc document.YAML,
	field ArgvField,
	known []string,
) (findings []report.Finding) {
	for _, name := range Vars(field.Value) {
		if allowedVar(name, field.Value, known) {
			continue
		}
		findings = append(findings, doc.ErrorAt("template.unknown_var", field.Path,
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
	return name == relayHookVariable && strings.Contains(value, RelayHookCommand)
}

func Vars(value string) (names []string) {
	for _, match := range regexp.MustCompile(templateVarPattern).FindAllStringSubmatch(value, -1) {
		names = append(names, match[1])
	}
	return names
}

func HasTemplateVar(value string) bool {
	return regexp.MustCompile(templateVarPattern).MatchString(value)
}

func verbRules(
	doc document.YAML,
	descriptor *spec.Descriptor,
) (findings []report.Finding) {
	all := Injections(descriptor)
	for _, name := range InjectionNames(descriptor) {
		findings = append(findings, stepVerbFindings(doc, name, all[name])...)
	}
	return findings
}

func stepVerbFindings(
	doc document.YAML,
	name string,
	steps inject.Steps,
) (findings []report.Finding) {
	for index, step := range steps {
		if knownVerb(step.Verb) {
			continue
		}
		findings = append(findings, doc.ErrorAt("inject.unknown_verb", fmt.Sprintf("%s[%d]", name, index),
			fmt.Sprintf("inject verb %q does not exist", step.Verb),
			"use pass_arg, set_env or write_file"))
	}
	return findings
}
