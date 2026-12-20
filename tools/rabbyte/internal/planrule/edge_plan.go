package planrule

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/layerrule"
)

const (
	apiPrefix = "api/"
	layerRule = 17
	firstLine = 1
)

func edgeFindings(
	file string,
	loaded plan,
) (findings []finding.Finding) {
	for _, from := range slices.Sorted(maps.Keys(loaded.Imports)) {
		for _, to := range loaded.Imports[from] {
			findings = append(findings, judge(file, from, to)...)
		}
	}
	return findings
}

func judge(
	file string,
	from string,
	to string,
) []finding.Finding {
	fromLocal, fromAPI := strings.CutPrefix(from, apiPrefix)
	toLocal, toAPI := strings.CutPrefix(to, apiPrefix)
	if !fromAPI || !toAPI {
		return nil
	}
	reason := layerrule.Edge(fromLocal, toLocal)
	if reason == "" {
		return nil
	}
	message := fmt.Sprintf("%s: %s", from, reason)
	return []finding.Finding{{Path: file, Line: firstLine, Rule: layerRule, Message: message}}
}
