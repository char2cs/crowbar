package manifest

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/action"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/identity"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/interop"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/open"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/page"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/permission"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/setting"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/trigger"
)

func validate(parsed document.Manifest) error {
	listing := check.Listing{UI: parsed.UI, Files: parsed.Files}
	checks := slices.Concat(
		packageChecks(parsed, listing),
		actionChecks(parsed.Contributes),
		surfaceChecks(parsed.Contributes, listing),
		offeringChecks(parsed, listing),
	)
	for _, checking := range checks {
		if err := checking(); err != nil {
			return err
		}
	}
	return nil
}

func packageChecks(
	parsed document.Manifest,
	listing check.Listing,
) []func() error {
	header := identity.Header{
		Manifest:       parsed.Manifest,
		ID:             parsed.ID,
		Name:           parsed.Name,
		Version:        parsed.Version,
		Author:         parsed.Author,
		Description:    parsed.Description,
		StorageVersion: parsed.StorageVersion,
	}
	return []func() error{
		func() error { return identity.Check(header) },
		func() error { return identity.CheckWorld(parsed.World, parsed.Wasm, listing) },
		func() error { return check.Files(listing) },
		func() error { return identity.CheckLimits(parsed.Limits) },
		func() error { return permission.Check(parsed.Grants) },
	}
}

func actionChecks(contributes document.Contributes) []func() error {
	pages := open.Pages{
		Modals:   page.ModalIDs(contributes.Modals),
		IDETabs:  page.TabIDs(contributes.IDETabs),
		Sidebars: page.SidebarIDs(contributes.Sidebars),
	}
	return []func() error{
		func() error { return folder.Check(contributes.Folders) },
		func() error { return document.CheckDeclared(contributes) },
		func() error { return action.CheckActions(contributes.Actions, pages) },
		func() error { return action.CheckCommands(contributes.Commands, pages) },
	}
}

func surfaceChecks(
	contributes document.Contributes,
	listing check.Listing,
) []func() error {
	return []func() error{
		func() error { return page.CheckTabs(listing, contributes.IDETabs) },
		func() error { return page.CheckViews(listing, contributes.Views) },
		func() error { return page.CheckSidebars(listing, contributes.Sidebars) },
		func() error { return page.CheckModals(listing, contributes.Modals) },
		func() error { return page.CheckRenderers(listing, contributes.BlockRenderers) },
		func() error { return page.CheckSettingsPage(listing, contributes.SettingsPage) },
		func() error { return page.CheckAttachments(contributes.AttachmentTypes) },
		func() error { return document.CheckReferences(contributes) },
	}
}

func offeringChecks(
	parsed document.Manifest,
	listing check.Listing,
) []func() error {
	return []func() error{
		func() error { return setting.Check(parsed.ID, parsed.Contributes.Settings) },
		func() error { return action.CheckTools(parsed.ID, listing, parsed.Contributes.Tools) },
		func() error { return trigger.CheckEvents(parsed.ID, listing, parsed.Events) },
		func() error { return trigger.CheckSchedule(parsed.Schedule) },
		func() error { return interop.Check(parsed.Provides, parsed.Uses, listing) },
	}
}
