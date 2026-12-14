package model

type ExtensionContributionsView struct {
	ID       string                `json:"id"`
	Name     string                `json:"name"`
	UIDigest string                `json:"uiDigest"`
	IDETabs  []ContributionIDETab  `json:"ideTabs"`
	Views    []ContributionView    `json:"views"`
	Modals   []ContributionModal   `json:"modals"`
	Commands []ContributionCommand `json:"commands"`
	Actions  []ContributionAction  `json:"actions"`
	Slots    []string              `json:"slots"`
	Folders  ContributionFolders   `json:"folders"`

	Settings     []ContributionSetting `json:"settings"`
	SettingsPage string                `json:"settingsPage"`
}
