package gesture

import (
	"slices"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

type StepMenu struct {
	Path []string `yaml:"path"`
}

func (m *StepMenu) Validate() error {
	if len(m.Path) == 0 {
		return kind.RequireText("path", "")
	}
	if slices.Contains(m.Path, "") {
		return kind.RequireText("path entry", "")
	}
	return nil
}
