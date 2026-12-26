package launch

type Command struct {
	Program     string
	DenyArgs    []string
	AllowConfig []string
	Env         []string
}
