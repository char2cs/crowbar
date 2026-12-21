package invocation

type Confirm struct {
	Title        string `yaml:"title"`
	Body         string `yaml:"body"`
	ConfirmLabel string `yaml:"confirm-label"`
	Destructive  bool   `yaml:"destructive"`
}
