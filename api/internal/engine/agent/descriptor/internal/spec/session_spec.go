package spec

type SessionSpec struct {
	Resume   *ArgSpec            `yaml:"resume"`
	Assign   *ArgSpec            `yaml:"assign"`
	Refused  *SessionRefusedSpec `yaml:"refused"`
	Persists string              `yaml:"persists"`
}
