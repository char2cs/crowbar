package shell

type State struct {
	Screen   string         `json:"screen"`
	Spaces   []SpaceEntry   `json:"spaces"`
	Tree     []TreeEntry    `json:"tree"`
	Tabs     []TabEntry     `json:"tabs"`
	Panes    []PaneEntry    `json:"panes"`
	Files    []FileEntry    `json:"files"`
	Targets  []string       `json:"targets"`
	Theme    string         `json:"theme"`
	Toasts   []ToastEntry   `json:"toasts"`
	Modal    *ModalEntry    `json:"modal"`
	Settings *SettingsEntry `json:"settings"`
	Focus    *FocusEntry    `json:"focus"`
	Window   *WindowEntry   `json:"window"`
}
