package prompt

type LiteralSpec struct {
	Match  *Match `yaml:"match"`
	Before string `yaml:"before"`
	After  string `yaml:"after"`
}
