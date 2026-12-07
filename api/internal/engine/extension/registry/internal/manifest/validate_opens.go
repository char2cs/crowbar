package manifest

import (
	"slices"
)

const (
	modeNew             = "new"
	modeImport          = "import"
	reasonOneTarget     = "must open exactly one of modal, new-thread, ide-tab or sidebar"
	reasonModalOnly     = "on-close and when belong to a modal"
	reasonNoModalOpens  = "a command never opens a modal"
	reasonNewThreadMode = "new-thread needs a mode"
)

func validateOpens(
	parsed Manifest,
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
	return resolveTarget(parsed, key, opens)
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
	parsed Manifest,
	key string,
	opens *Opens,
) error {
	contributes := parsed.Contributes
	switch {
	case opens.Modal != "":
		return resolveID(member(key, "modal"), opens.Modal, modalIDs(contributes.Modals))
	case opens.IDETab != "":
		return resolveID(member(key, "ide-tab"), opens.IDETab, tabIDs(contributes.IDETabs))
	case opens.Sidebar != "":
		return resolveID(member(key, "sidebar"), opens.Sidebar, sidebarIDs(contributes.Sidebars))
	}
	return requireOneOf(member(member(key, "new-thread"), "mode"), opens.NewThread.Mode, modeNew, modeImport)
}

func resolveID(
	key string,
	id string,
	declared []string,
) error {
	if slices.Contains(declared, id) {
		return nil
	}
	return rejectf(key, reasonUnknownRef, id)
}

func modalIDs(modals []Modal) (ids []string) {
	ids = make([]string, 0, len(modals))
	for _, modal := range modals {
		ids = append(ids, modal.ID)
	}
	return ids
}

func tabIDs(tabs []IDETab) (ids []string) {
	ids = make([]string, 0, len(tabs))
	for _, tab := range tabs {
		ids = append(ids, tab.ID)
	}
	return ids
}

func sidebarIDs(sidebars []Sidebar) (ids []string) {
	ids = make([]string, 0, len(sidebars))
	for _, sidebar := range sidebars {
		ids = append(ids, sidebar.ID)
	}
	return ids
}
