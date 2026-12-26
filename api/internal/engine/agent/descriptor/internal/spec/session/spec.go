package session

type Spec struct {
	Resume   *ArgSpec     `yaml:"resume"`
	Assign   *ArgSpec     `yaml:"assign"`
	Refused  *RefusedSpec `yaml:"refused"`
	Persists string       `yaml:"persists"`
}
