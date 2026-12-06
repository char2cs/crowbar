package scenario

type FileCheck struct {
	Path     string `yaml:"path"`
	Contains string `yaml:"contains"`
}

func (f *FileCheck) Validate() error {
	return requireText("path", f.Path)
}
