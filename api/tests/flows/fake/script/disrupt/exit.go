package disrupt

const defaultExitCode = 1

type Exit struct {
	Code *int `yaml:"code"`
}

func (e Exit) Validate() error {
	return nil
}

func (e Exit) ExitCode() int {
	if e.Code == nil {
		return defaultExitCode
	}
	return *e.Code
}
