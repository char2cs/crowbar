package model

type ContributionsView struct {
	Cursor     uint64                       `json:"cursor"`
	Extensions []ExtensionContributionsView `json:"extensions"`
}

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

	Settings     []ContributionSetting `json:"settings"`
	SettingsPage string                `json:"settingsPage"`
}

type ContributionSetting struct {
	Key         string `json:"key"`
	Section     string `json:"section"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Type        string `json:"type"`
	Default     any    `json:"default"`
	Scope       string `json:"scope"`
}

type ContributionIDETab struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Icon  string `json:"icon"`
	Entry string `json:"entry"`
	When  string `json:"when"`
}

type ContributionView struct {
	ID    string `json:"id"`
	Entry string `json:"entry"`
	For   string `json:"for"`
}

type ContributionModal struct {
	ID     string   `json:"id"`
	Title  string   `json:"title"`
	Entry  string   `json:"entry"`
	Size   string   `json:"size"`
	Params []string `json:"params"`
}

type ContributionCommand struct {
	ID         string             `json:"id"`
	Title      string             `json:"title"`
	When       string             `json:"when"`
	Keybinding string             `json:"keybinding"`
	Opens      *ContributionOpens `json:"opens,omitempty"`
}

type ContributionOpens struct {
	Modal     string                 `json:"modal"`
	OnClose   string                 `json:"onClose"`
	When      string                 `json:"when"`
	NewThread *ContributionNewThread `json:"newThread,omitempty"`
	IDETab    string                 `json:"ideTab"`
	Sidebar   string                 `json:"sidebar"`
}

type ContributionNewThread struct {
	Mode string `json:"mode"`
}

type ContributionAction struct {
	ID        string                      `json:"id"`
	Surface   string                      `json:"surface"`
	Placement string                      `json:"placement"`
	Label     string                      `json:"label"`
	Icon      string                      `json:"icon"`
	Tooltip   string                      `json:"tooltip"`
	Order     string                      `json:"order"`
	Parent    string                      `json:"parent"`
	On        string                      `json:"on"`
	Input     *ContributionDirectoryInput `json:"input,omitempty"`
	Hold      bool                        `json:"hold"`
	Retry     bool                        `json:"retry"`
	Opens     *ContributionOpens          `json:"opens,omitempty"`
	Confirm   *ContributionConfirm        `json:"confirm,omitempty"`
}

type ContributionDirectoryInput struct {
	Title  string `json:"title"`
	Submit string `json:"submit"`
}

type ContributionConfirm struct {
	Title        string `json:"title"`
	Body         string `json:"body"`
	ConfirmLabel string `json:"confirmLabel"`
	Destructive  bool   `json:"destructive"`
}
