package open

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

const (
	modeNew             = "new"
	modeImport          = "import"
	whenWorkAtRisk      = "work-at-risk"
	reasonOneTarget     = "must open exactly one of modal, new-thread, ide-tab, sidebar or command"
	reasonOneWay        = "must name exactly one of mode or flow"
	reasonModalOnly     = "on-close and when belong to a modal"
	reasonModalWhenOnly = "must be " + whenWorkAtRisk
)

type Targets struct {
	Modals   []string
	IDETabs  []string
	Sidebars []string
	Flows    []string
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
	if opens.When != "" && opens.When != whenWorkAtRisk {
		return check.Reject(check.Member(key, "when"), reasonModalWhenOnly)
	}
	return resolveTarget(targets, key, opens)
}

func countTargets(opens *Contribution) int {
	named := []string{opens.Modal, opens.IDETab, opens.Sidebar, opens.Command}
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
	case opens.Command != "":
		return check.OneOf(check.Member(key, "command"), opens.Command, manifest.HostCommands()...)
	}
	return resolveNewThread(targets, check.Member(key, "new-thread"), *opens.NewThread)
}

func resolveNewThread(
	targets Targets,
	key string,
	opened NewThread,
) error {
	named := []string{opened.Mode, opened.Flow}
	if len(slices.DeleteFunc(named, func(name string) bool { return name == "" })) != 1 {
		return check.Reject(key, reasonOneWay)
	}
	if opened.Flow != "" {
		return check.Declared(check.Member(key, "flow"), opened.Flow, targets.Flows)
	}
	return check.OneOf(check.Member(key, "mode"), opened.Mode, modeNew, modeImport)
}
