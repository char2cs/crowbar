package spec

type PermissionLevelSpec struct {
	Apply          InjectSteps       `yaml:"apply"`
	Vars           map[string]string `yaml:"vars"`
	VarsAfterLeave map[string]string `yaml:"vars_after_leave"`
}
