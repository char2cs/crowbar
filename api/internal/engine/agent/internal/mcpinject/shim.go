package mcpinject

type Shim struct {
	Name    string    `json:"name"`
	Command string    `json:"command"`
	Args    []string  `json:"args"`
	Env     []ShimEnv `json:"env"`
}
