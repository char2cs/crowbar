package mcpinject

type Injection struct {
	Args    []string
	Env     []string
	Allow   []string
	Servers []Shim
}
