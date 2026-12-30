package contributioncatalog

import (
	"github.com/char2cs/crowbar/api/internal/app/model/actionview"
	"github.com/char2cs/crowbar/api/internal/app/model/contributionview"
	"github.com/char2cs/crowbar/api/internal/app/model/contributionview/newthread"
)

type Extension struct {
	ID        string                      `json:"id"`
	Name      string                      `json:"name"`
	UIDigest  string                      `json:"uiDigest"`
	IDETabs   []contributionview.IDETab   `json:"ideTabs"`
	Sidebars  []Sidebar                   `json:"sidebars"`
	Views     []contributionview.View     `json:"views"`
	Modals    []contributionview.Modal    `json:"modals"`
	Commands  []actionview.Command        `json:"commands"`
	Flows     []newthread.Flow            `json:"flows"`
	Shortcuts []contributionview.Shortcut `json:"shortcuts"`
	Actions   []actionview.Action         `json:"actions"`
	Slots     []string                    `json:"slots"`
	Folders   contributionview.Folders    `json:"folders"`

	SettingsDeclaration
}
