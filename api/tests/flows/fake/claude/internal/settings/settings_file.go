package settings

import (
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/hook"
)

type settingsFile struct {
	Hooks      map[string][]settingsMatcher `json:"hooks"`
	StatusLine hook.Hook                    `json:"statusLine"`
}
