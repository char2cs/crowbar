package script

type Release struct {
	Shells []string `yaml:"shells"`
}

func (r Release) Validate() error {
	if len(r.Shells) == 0 {
		return requireText("shells", "")
	}
	return nil
}
