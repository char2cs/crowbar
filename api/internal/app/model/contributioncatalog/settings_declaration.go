package contributioncatalog

import (
	"github.com/char2cs/crowbar/api/internal/app/model/contributionview"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type SettingsDeclaration struct {
	Settings     []contributionview.Setting `json:"settings"`
	SettingsPage string                     `json:"settingsPage"`
}

func SettingsDeclarationOf(
	settings []registry.Setting,
	page string,
) (
	declared SettingsDeclaration,
) {
	declared = SettingsDeclaration{
		Settings:     make([]contributionview.Setting, 0, len(settings)),
		SettingsPage: page,
	}
	for _, setting := range settings {
		declared.Settings = append(declared.Settings, contributionview.Setting(setting))
	}
	return declared
}
