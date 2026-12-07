package spec

type PermissionSpec struct {
	Strategy string                         `yaml:"strategy"`
	Levels   map[string]PermissionLevelSpec `yaml:"levels"`
}
