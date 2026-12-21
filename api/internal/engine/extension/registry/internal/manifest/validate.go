package manifest

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/action"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/event"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/identity"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/panel"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/setting"
)

func validate(parsed document.Manifest) error {
	checks := []func(document.Manifest) error{
		identity.Check,
		identity.CheckWorld,
		check.Files,
		identity.CheckLimits,
		check.Grants,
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
	for _, checking := range checks {
		if err := checking(parsed); err != nil {
			return err
		}
	}
	return nil
}
