package contribution

import (
	"slices"
)

const (
	modeNew             = "new"
	modeImport          = "import"
	whenWorkAtRisk      = "work-at-risk"
	reasonOneTarget     = "must open exactly one of modal, new-thread, ide-tab or sidebar"
	reasonModalOnly     = "on-close and when belong to a modal"
	reasonModalRow      = "a modal opens only from a row button or menu item"
	reasonNoModalOpens  = "a command never opens a modal"
	reasonModalWhenOnly = "must be " + whenWorkAtRisk
)

func checkActionOpens(
	set Set,
	key string,
	action Action,
) error {
	if action.Opens == nil {
		return nil
	}
	at := member(key, "opens")
	if action.Opens.Modal != "" && action.Surface != surfaceRow {
		return reject(member(at, "modal"), reasonModalRow)
	}
	return checkOpens(set, at, action.Opens)
}

func checkOpens(
	set Set,
	key string,
	opens *Opens,
) error {
	if countTargets(opens) != 1 {
		return reject(key, reasonOneTarget)
	}
	modalFields := opens.OnClose != "" || opens.When != ""
	if opens.Modal == "" && modalFields {
		return reject(key, reasonModalOnly)
	}
	if opens.When != "" && opens.When != whenWorkAtRisk {
		return reject(member(key, "when"), reasonModalWhenOnly)
	}
	return resolveTarget(set, key, opens)
}

func countTargets(opens *Opens) int {
	named := []string{opens.Modal, opens.IDETab, opens.Sidebar}
	count := len(slices.DeleteFunc(named, func(name string) bool { return name == "" }))
	if opens.NewThread != nil {
		count++
	}
	return count
}

func resolveTarget(
	set Set,
	key string,
	opens *Opens,
) error {
	switch {
	case opens.Modal != "":
		return requireDeclared(member(key, "modal"), opens.Modal, idsOf(set.Modals, func(modal Modal) string { return modal.ID }))
	case opens.IDETab != "":
		return requireDeclared(member(key, "ide-tab"), opens.IDETab, idsOf(set.IDETabs, func(tab IDETab) string { return tab.ID }))
	case opens.Sidebar != "":
		return requireDeclared(member(key, "sidebar"), opens.Sidebar, idsOf(set.Sidebars, func(sidebar Sidebar) string { return sidebar.ID }))
	}
	return requireOneOf(member(member(key, "new-thread"), "mode"), opens.NewThread.Mode, modeNew, modeImport)
}

func idsOf[T any](
	items []T,
	id func(T) string,
) (ids []string) {
	ids = make([]string, 0, len(items))
	for _, item := range items {
		ids = append(ids, id(item))
	}
	return ids
}
