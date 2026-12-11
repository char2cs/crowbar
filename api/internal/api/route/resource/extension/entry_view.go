package extension

type entryView struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	UIDigest string   `json:"uiDigest"`
	IDETabs  any      `json:"ideTabs"`
	Views    any      `json:"views"`
	Modals   any      `json:"modals"`
	Commands any      `json:"commands"`
	Actions  any      `json:"actions"`
	Slots    []string `json:"slots"`
}
