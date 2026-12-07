package layerrule

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/goimport"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gomod"
)

const (
	layerRule       = 17
	deniedMessage   = "imports %s: %s"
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

func Violation(
	from Place,
	to Place,
) string {
	if from.contains(to) {
		return ""
	}
	for _, each := range rules() {
		if reason := each(from, to); reason != "" {
			return fmt.Sprintf(deniedMessage, to.Path, reason)
		}
	}
	return ""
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
		inside := local && strings.HasPrefix(relative, internalPrefix)
		if inside && !found.Test {
			findings = append(findings, judge(found, Classify(found.Dir), Classify(relative))...)
		}
	}
	return findings, nil
}

func judge(
	found goimport.Import,
	from Place,
	to Place,
) []finding.Finding {
	reason := Violation(from, to)
	if reason == "" {
		return nil
	}
	return []finding.Finding{{Path: found.File, Line: found.Line, Rule: layerRule, Message: reason}}
}

func rules() []rule {
	return []rule{
		appToAPIRule,
		apiEntryRule,
		ownRootRule,
		leafRule,
		onlyLayers(LayerDomain, domainReason, LayerDomain),
		onlyLayers(LayerCore, coreReason, LayerDomain, LayerCore),
		onlyLayers(LayerAdapter, adapterReason, LayerDomain, LayerCore),
		engineRule,
		agentStageRule,
		restrict(LayerRepository, repositoryReason, repositoryAllows),
		restrict(LayerFlow, flowReason, flowAllows),
		restrict(LayerUsecase, usecaseReason, usecaseAllows),
		restrict(LayerAccess, accessReason, accessAllows),
		apiRule,
	}
}
