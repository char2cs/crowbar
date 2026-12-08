package scenario

import "slices"

type StepMenu struct {
	Path []string `yaml:"path"`
}

func (m *StepMenu) Validate() error {
	if len(m.Path) == 0 {
		return requireText("path", "")
	}
	if slices.Contains(m.Path, "") {
		return requireText("path entry", "")
	}
	return nil
}
