package model

type ToolEvent struct {
	ID        string
	Name      string
	Kind      string
	Locations []ToolLocation

	Target string
	Input  []byte
	Result []byte
	Status string

	Title       string
	MCPServer   string
	MCPTool     string
	ExitCode    *int
	Interrupted bool

	EditBefore string
	EditAfter  string
	Output     string
	Cwd        string
	Diff       string
	Patch      []PatchHunk

	Error      string
	DurationMS int

	SpawnsScope    string
	AddressesScope string

	SpawnsShell     string
	StopsShell      string
	ShellKind       string
	ShellPersistent bool
	ShellTimeoutMS  int
	ShellRef        string
}
