package discover

type ModelFieldMatch struct {
	Field  string `yaml:"field"`
	Equals any    `yaml:"equals"`
}
