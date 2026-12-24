package open

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/check"
)

const (
	modeNew             = "new"
	modeImport          = "import"
	reasonOneTarget     = "must open exactly one of modal, new-thread, ide-tab or sidebar"
	reasonModalOnly     = "on-close and when belong to a modal"
	reasonModalWhenOnly = "must be " + consent.WorkAtRiskReason
)

type Targets struct {
	Modals   []string
	IDETabs  []string
	Sidebars []string
}

func Check(
	targets Targets,
	key string,
	opens *Contribution,
) error {
	if countTargets(opens) != 1 {
		return check.Reject(key, reasonOneTarget)
	}
	modalFields := opens.OnClose != "" || opens.When != ""
	if opens.Modal == "" && modalFields {
		return check.Reject(key, reasonModalOnly)
	}
	if opens.When != "" && opens.When != consent.WorkAtRiskReason {
		return check.Reject(check.Member(key, "when"), reasonModalWhenOnly)
	}
	return resolveTarget(targets, key, opens)
}

func countTargets(opens *Contribution) int {
	named := []string{opens.Modal, opens.IDETab, opens.Sidebar}
	count := len(slices.DeleteFunc(named, func(name string) bool { return name == "" }))
	if opens.NewThread != nil {
		count++
	}
	return count
}

func resolveTarget(
	targets Targets,
	key string,
	opens *Contribution,
) error {
	switch {
	case opens.Modal != "":
		return check.Declared(check.Member(key, "modal"), opens.Modal, targets.Modals)
	case opens.IDETab != "":
		return check.Declared(check.Member(key, "ide-tab"), opens.IDETab, targets.IDETabs)
	case opens.Sidebar != "":
		return check.Declared(check.Member(key, "sidebar"), opens.Sidebar, targets.Sidebars)
	}
	return check.OneOf(check.Member(check.Member(key, "new-thread"), "mode"), opens.NewThread.Mode, modeNew, modeImport)
}
