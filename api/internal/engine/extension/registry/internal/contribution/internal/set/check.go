package set

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/action"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/attachment"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/command"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/flow"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/modal"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/open"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/page"
)

func Check(set Contributions) error {
	checks := []func(Contributions) error{
		checkDeclared,
		checkFolders,
		checkActions,
		checkCommands,
		checkPages,
		checkModals,
		checkReferences,
	}
	for _, check := range checks {
		if err := check(set); err != nil {
			return err
		}
	}
	return nil
}

func checkFolders(set Contributions) error {
	return folder.Check(set.Folders)
}

func checkActions(set Contributions) error {
	return action.Check(set.Actions, DeclaredIDs(set), targets(set))
}

func checkCommands(set Contributions) error {
	return command.Check(set.Commands, targets(set))
}

func checkPages(set Contributions) error {
	return page.Check(set.IDETabs, set.Views, set.Sidebars)
}

func checkModals(set Contributions) error {
	return modal.Check(set.Modals)
}

func checkReferences(set Contributions) error {
	declared := DeclaredIDs(set)
	if err := folder.CheckRefs(set.Folders, declared); err != nil {
		return err
	}
	if err := action.CheckClose(set.Actions, declared); err != nil {
		return err
	}
	return attachment.CheckOpens(set.AttachmentTypes, declared)
}

func DeclaredIDs(set Contributions) (ids []string) {
	ids = make([]string, 0, len(set.Actions)+len(set.Handlers)+len(set.Commands))
	for _, item := range set.Actions {
		ids = append(ids, item.ID)
	}
	ids = append(ids, set.Handlers...)
	for _, item := range set.Commands {
		ids = append(ids, item.ID)
	}
	return ids
}

func targets(set Contributions) open.Targets {
	return open.Targets{
		Modals:   idsOf(set.Modals, func(item modal.Declaration) string { return item.ID }),
		IDETabs:  idsOf(set.IDETabs, func(item page.IDETab) string { return item.ID }),
		Sidebars: idsOf(set.Sidebars, func(item page.Sidebar) string { return item.ID }),
		Flows:    idsOf(set.Flows, func(item flow.Declaration) string { return item.ID }),
	}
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
