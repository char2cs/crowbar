package settingsview

import "time"

type GrantView struct {
	Extension  string    `json:"extension"`
	Capability string    `json:"capability"`
	State      string    `json:"state"`
	Basis      string    `json:"basis,omitempty"`
	Client     string    `json:"client,omitempty"`
	DecidedAt  time.Time `json:"decidedAt,omitzero"`
}
