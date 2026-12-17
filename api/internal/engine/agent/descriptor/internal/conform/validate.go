package conform

import (
	"cmp"
	"slices"

	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/core/svgicon"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/parse"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func Validate(
	raw []byte,
	icons *svgicon.Validator,
) (
	report Report,
) {
	var root yaml.Node
	if err := yaml.Unmarshal(raw, &root); err != nil {
		return Report{Findings: []Finding{syntaxFinding(err)}}
	}
	doc := document{root: &root}
	descriptor, failures := check(raw)
	report = Report{ID: probeID(doc), Findings: unknownFields(raw, doc)}
	for _, failure := range failures {
		report.Findings = append(report.Findings, loadFinding(doc, failure))
	}
	if descriptor != nil {
		report.Findings = append(report.Findings, descriptorRules(doc, descriptor, icons)...)
	}
	slices.SortStableFunc(report.Findings, byLine)
	return report
}

func byLine(
	left Finding,
	right Finding,
) int {
	return cmp.Compare(left.Line, right.Line)
}

func descriptorRules(
	doc document,
	descriptor *spec.Descriptor,
	icons *svgicon.Validator,
) []Finding {
	return slices.Concat(
		sessionRules(doc, descriptor),
		templateRules(doc, descriptor),
		channelRules(doc, descriptor),
		safetyRules(doc, descriptor, icons),
		lifecycleRules(doc, descriptor),
		noticeRules(doc, descriptor),
	)
}

func syntaxFinding(err error) Finding {
	return Finding{
		Rule:     "yaml.syntax",
		Severity: SeverityError,
		Line:     errorLine(err.Error()),
		Message:  err.Error(),
		Hint:     "fix the YAML syntax; nothing else can be checked until it parses",
	}
}

func unknownFields(
	raw []byte,
	doc document,
) (findings []Finding) {
	messages := parse.UnknownKeys(raw)
	findings = make([]Finding, 0, len(messages))
	for _, message := range messages {
		line := errorLine(message)
		findings = append(findings, Finding{
			Rule:     "yaml.unknown_field",
			Severity: SeverityError,
			Path:     doc.pathAt(line),
			Line:     line,
			Message:  message,
			Hint:     "remove the key or correct its spelling; unknown keys are otherwise ignored",
		})
	}
	return findings
}

func probeID(doc document) string {
	if node := doc.lookup("id"); node != nil {
		return node.Value
	}
	return ""
}
