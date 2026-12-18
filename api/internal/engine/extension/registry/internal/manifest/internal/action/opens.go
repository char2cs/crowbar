package action

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

const (
	modeNew            = "new"
	modeImport         = "import"
	reasonOneTarget    = "must open exactly one of modal, new-thread, ide-tab or sidebar"
	reasonModalOnly    = "on-close and when belong to a modal"
	reasonUnknownRef   = "refers to %q, which is not declared"
	reasonNoModalOpens = "a command never opens a modal"
)

func validateOpens(
	parsed document.Manifest,
	key string,
	opens *document.Opens,
) error {
	if countTargets(opens) != 1 {
		return refuse.Reject(key, reasonOneTarget)
	}
	modalFields := opens.OnClose != "" || opens.When != ""
	if opens.Modal == "" && modalFields {
		return refuse.Reject(key, reasonModalOnly)
	}
	return resolveTarget(parsed, key, opens)
}

func countTargets(opens *document.Opens) int {
	named := []string{opens.Modal, opens.IDETab, opens.Sidebar}
	count := len(slices.DeleteFunc(named, func(name string) bool { return name == "" }))
	if opens.NewThread != nil {
		count++
	}
	return count
}

func resolveTarget(
	parsed document.Manifest,
	key string,
	opens *document.Opens,
) error {
	contributes := parsed.Contributes
	switch {
	case opens.Modal != "":
		return resolveID(refuse.Member(key, "modal"), opens.Modal, ModalIDs(contributes.Modals))
	case opens.IDETab != "":
		return resolveID(refuse.Member(key, "ide-tab"), opens.IDETab, TabIDs(contributes.IDETabs))
	case opens.Sidebar != "":
		return resolveID(refuse.Member(key, "sidebar"), opens.Sidebar, SidebarIDs(contributes.Sidebars))
	}
	return refuse.OneOf(refuse.Member(refuse.Member(key, "new-thread"), "mode"), opens.NewThread.Mode, modeNew, modeImport)
}

func resolveID(
	key string,
	id string,
	declared []string,
) error {
	if slices.Contains(declared, id) {
		return nil
	}
	return refuse.Rejectf(key, reasonUnknownRef, id)
}

func ModalIDs(modals []document.Modal) (ids []string) {
	ids = make([]string, 0, len(modals))
	for _, modal := range modals {
		ids = append(ids, modal.ID)
	}
	return ids
}

func TabIDs(tabs []document.IDETab) (ids []string) {
	ids = make([]string, 0, len(tabs))
	for _, tab := range tabs {
		ids = append(ids, tab.ID)
	}
	return ids
}

func SidebarIDs(sidebars []document.Sidebar) (ids []string) {
	ids = make([]string, 0, len(sidebars))
	for _, sidebar := range sidebars {
		ids = append(ids, sidebar.ID)
	}
	return ids
}
