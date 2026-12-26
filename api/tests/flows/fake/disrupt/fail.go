package disrupt

type Fail struct {
	Reason  string `yaml:"reason"`
	Kind    string `yaml:"kind"`
	Detail  string `yaml:"detail"`
	Message string `yaml:"message"`
}

func (f Fail) Validate() error {
	return nil
}
