package actionview

import "github.com/char2cs/crowbar/api/internal/app/model/actionview/prompt"

type Action struct {
	ID        string        `json:"id"`
	Surface   string        `json:"surface"`
	Placement string        `json:"placement"`
	Label     string        `json:"label"`
	Icon      string        `json:"icon"`
	Tooltip   string        `json:"tooltip"`
	Order     string        `json:"order"`
	Parent    string        `json:"parent"`
	On        string        `json:"on"`
	Input     *prompt.Input `json:"input,omitempty"`
	Hold      bool          `json:"hold"`
	Retry     bool          `json:"retry"`
	Opens     *Opens        `json:"opens,omitempty"`
	Confirm   *Confirm      `json:"confirm,omitempty"`
}
