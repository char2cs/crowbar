package layerrule

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/layerrule/internal/place"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/layerrule/internal/policy"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/goimport"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gomod"
)

const (
	layerRule       = 17
	moduleSeparator = "/"
)

func Run(roots []string) (
	findings []finding.Finding,
	err error,
) {
	for _, root := range roots {
		found, err := inspect(root)
		if err != nil {
			return nil, err
		}
		findings = append(findings, found...)
	}
	return finding.Unique(findings), nil
}

func inspect(root string) (
	findings []finding.Finding,
	err error,
) {
	module, err := gomod.Module(root)
	if err != nil {
		return nil, fmt.Errorf("layers: %w", err)
	}
	imports, err := goimport.Scan(root)
	if err != nil {
		return nil, fmt.Errorf("layers: %w", err)
	}
	for _, found := range imports {
		relative, local := strings.CutPrefix(found.Path, module+moduleSeparator)
		inside := local && strings.HasPrefix(relative, place.InternalPrefix)
		if inside && !found.Test {
			findings = append(findings, judge(found, place.Classify(found.Dir), place.Classify(relative))...)
		}
	}
	return findings, nil
}

func judge(
	found goimport.Import,
	from place.Place,
	to place.Place,
) []finding.Finding {
	reason := policy.Violation(from, to)
	if reason == "" {
		return nil
	}
	return []finding.Finding{{Path: found.File, Line: found.Line, Rule: layerRule, Message: reason}}
}
