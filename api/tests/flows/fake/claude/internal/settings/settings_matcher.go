package settings

import (
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/hook"
)

type settingsMatcher struct {
	Matcher string      `json:"matcher"`
	Hooks   []hook.Hook `json:"hooks"`
}
