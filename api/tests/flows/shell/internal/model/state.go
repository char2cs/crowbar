package model

import (
	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/chrome"
	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/workbench"
)

type State struct {
	Screen   string                 `json:"screen"`
	Backend  string                 `json:"backend"`
	Hosts    []HostEntry            `json:"hosts"`
	Spaces   []workbench.SpaceEntry `json:"spaces"`
	Tree     []workbench.TreeEntry  `json:"tree"`
	Tabs     []workbench.TabEntry   `json:"tabs"`
	Panes    []workbench.PaneEntry  `json:"panes"`
	Files    []workbench.FileEntry  `json:"files"`
	Targets  []string               `json:"targets"`
	Theme    string                 `json:"theme"`
	Toasts   []workbench.ToastEntry `json:"toasts"`
	Modal    *chrome.ModalEntry     `json:"modal"`
	Popover  string                 `json:"popover"`
	Settings *chrome.SettingsEntry  `json:"settings"`
	Focus    *chrome.FocusEntry     `json:"focus"`
	Window   *chrome.WindowEntry    `json:"window"`
}
