package invoke

import "github.com/char2cs/crowbar/api/tests/flows/scenario/kind"

type FileCheck struct {
	Path     string `yaml:"path"`
	Contains string `yaml:"contains"`
}

func (f *FileCheck) Validate() error {
	return kind.RequireText("path", f.Path)
}
