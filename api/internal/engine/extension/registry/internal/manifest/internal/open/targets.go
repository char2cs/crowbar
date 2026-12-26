package open

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

const (
	modeNew         = "new"
	modeImport      = "import"
	reasonOneTarget = "must open exactly one of modal, new-thread, ide-tab or sidebar"
	reasonModalOnly = "on-close and when belong to a modal"
)

type Targets struct {
	Modal     string     `yaml:"modal"`
	OnClose   string     `yaml:"on-close"`
	When      string     `yaml:"when"`
	NewThread *NewThread `yaml:"new-thread"`
	IDETab    string     `yaml:"ide-tab"`
	Sidebar   string     `yaml:"sidebar"`
}

func Check(
	pages Pages,
	key string,
	opens *Targets,
) error {
	if countTargets(opens) != 1 {
		return refuse.Reject(key, reasonOneTarget)
	}
	modalFields := opens.OnClose != "" || opens.When != ""
	if opens.Modal == "" && modalFields {
		return refuse.Reject(key, reasonModalOnly)
	}
	return resolveTarget(pages, key, opens)
}

func countTargets(opens *Targets) int {
	named := []string{opens.Modal, opens.IDETab, opens.Sidebar}
	count := len(slices.DeleteFunc(named, func(name string) bool { return name == "" }))
	if opens.NewThread != nil {
		count++
	}
	return count
}

func resolveTarget(
	pages Pages,
	key string,
	opens *Targets,
) error {
	switch {
	case opens.Modal != "":
		return resolveID(refuse.Member(key, "modal"), opens.Modal, pages.Modals)
	case opens.IDETab != "":
		return resolveID(refuse.Member(key, "ide-tab"), opens.IDETab, pages.IDETabs)
	case opens.Sidebar != "":
		return resolveID(refuse.Member(key, "sidebar"), opens.Sidebar, pages.Sidebars)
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
	return refuse.Rejectf(key, refuse.ReasonUnknownRef, id)
}
