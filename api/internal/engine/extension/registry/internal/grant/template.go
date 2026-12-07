package grant

type Template struct {
	Program     string
	DenyArgs    []string
	AllowConfig []string
	Env         []string
}
