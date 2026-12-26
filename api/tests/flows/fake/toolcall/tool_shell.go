package toolcall

type ToolShell struct {
	SpawnsShell     string `yaml:"spawns_shell"`
	StopsShell      string `yaml:"stops_shell"`
	ShellRef        string `yaml:"shell_ref"`
	ShellKind       string `yaml:"shell_kind"`
	ShellPersistent bool   `yaml:"shell_persistent"`
	ShellTimeoutMS  int    `yaml:"shell_timeout_ms"`
}
