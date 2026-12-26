package safety

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/document"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/report"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

const (
	versionPattern = `^\d+(\.\d+)*$`
	decimalBase    = 10
)

func versionRules(
	doc document.YAML,
	descriptor *spec.Descriptor,
) (findings []report.Finding) {
	versions := descriptor.ProtocolVersion
	if versions == nil {
		return nil
	}
	findings = append(findings, boundFindings(doc, "min", versions.Min)...)
	findings = append(findings, boundFindings(doc, "max", versions.Max)...)
	bounded := versions.Min != "" && versions.Max != ""
	valid := len(findings) == 0 && bounded
	if valid && versionAfter(versions.Min, versions.Max) {
		findings = append(findings, doc.ErrorAt("version.range", "protocol_version",
			fmt.Sprintf("min %s is above max %s: no CLI version can pass", versions.Min, versions.Max),
			"swap or widen the range"))
	}
	return findings
}

func boundFindings(
	doc document.YAML,
	key string,
	value string,
) []report.Finding {
	if value == "" || regexp.MustCompile(versionPattern).MatchString(value) {
		return nil
	}
	return []report.Finding{doc.ErrorAt("version.range", "protocol_version."+key,
		fmt.Sprintf("%q is not a dotted numeric version", value),
		"write it as 0.156 or 0.156.1")}
}

func versionAfter(
	left string,
	right string,
) bool {
	leftParts, rightParts := strings.Split(left, "."), strings.Split(right, ".")
	for index := 0; index < max(len(leftParts), len(rightParts)); index++ {
		leftPart, rightPart := versionPart(leftParts, index), versionPart(rightParts, index)
		if leftPart != rightPart {
			return leftPart > rightPart
		}
	}
	return false
}

func versionPart(
	parts []string,
	index int,
) (number int) {
	if index >= len(parts) {
		return 0
	}
	for _, digit := range parts[index] {
		number = number*decimalBase + int(digit-'0')
	}
	return number
}
