package manifest

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/action"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/event"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/file"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/grant"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/identity"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/panel"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/setting"
)

func validate(parsed document.Manifest) error {
	checks := []func(document.Manifest) error{
		identity.Check,
		identity.CheckWorld,
		file.Check,
		identity.CheckLimits,
		grant.Check,
		action.CheckFolders,
		action.CheckDeclared,
		action.CheckActions,
		action.CheckCommands,
		panel.CheckPages,
		panel.CheckModals,
		panel.CheckAttachments,
		action.CheckReferences,
		setting.CheckSettings,
		setting.CheckTools,
		event.CheckEvents,
		event.CheckSchedule,
		event.CheckInterop,
	}
	for _, check := range checks {
		if err := check(parsed); err != nil {
			return err
		}
	}
	return nil
}
