package conform

import (
	"cmp"
	"slices"

	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/core/svgicon"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/channel"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/document"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/load"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/report"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/safety"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/template"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/parse"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func Validate(
	raw []byte,
	icons *svgicon.Validator,
) (
	reportValue report.Summary,
) {
	var root yaml.Node
	if err := yaml.Unmarshal(raw, &root); err != nil {
		return report.Summary{Findings: []report.Finding{syntaxFinding(err)}}
	}
	doc := document.YAML{Root: &root}
	descriptor, failures := load.Check(raw)
	reportValue = report.Summary{ID: probeID(doc), Findings: unknownFields(raw, doc)}
	for _, failure := range failures {
		reportValue.Findings = append(reportValue.Findings, load.Finding(doc, failure))
	}
	if descriptor != nil {
		reportValue.Findings = append(reportValue.Findings, descriptorRules(doc, descriptor, icons)...)
	}
	slices.SortStableFunc(reportValue.Findings, byLine)
	return reportValue
}

func byLine(
	left report.Finding,
	right report.Finding,
) int {
	return cmp.Compare(left.Line, right.Line)
}

func descriptorRules(
	doc document.YAML,
	descriptor *spec.Descriptor,
	icons *svgicon.Validator,
) []report.Finding {
	return slices.Concat(
		channel.SessionRules(doc, descriptor),
		template.Rules(doc, descriptor),
		channel.Rules(doc, descriptor),
		safety.Rules(doc, descriptor, icons),
		lifecycle.Rules(doc, descriptor),
		lifecycle.NoticeRules(doc, descriptor),
	)
}

func syntaxFinding(err error) report.Finding {
	return report.Finding{
		Rule:     "yaml.syntax",
		Severity: report.SeverityError,
		Line:     document.ErrorLine(err.Error()),
		Message:  err.Error(),
		Hint:     "fix the YAML syntax; nothing else can be checked until it parses",
	}
}

func unknownFields(
	raw []byte,
	doc document.YAML,
) (findings []report.Finding) {
	messages := parse.UnknownKeys(raw)
	findings = make([]report.Finding, 0, len(messages))
	for _, message := range messages {
		line := document.ErrorLine(message)
		findings = append(findings, report.Finding{
			Rule:     "yaml.unknown_field",
			Severity: report.SeverityError,
			Path:     doc.PathAt(line),
			Line:     line,
			Message:  message,
			Hint:     "remove the key or correct its spelling; unknown keys are otherwise ignored",
		})
	}
	return findings
}

func probeID(doc document.YAML) string {
	if node := doc.Lookup("id"); node != nil {
		return node.Value
	}
	return ""
}
