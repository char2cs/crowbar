package tool

const (
	Pre  = "pre"
	Post = "post"
	Fail = "fail"
)

const (
	KindMCP      = "mcp"
	KindSubagent = "subagent"
	KindRead     = "read"
	KindEdit     = "edit"
	KindExecute  = "execute"
	KindMeta     = "meta"
)

type Call struct {
	ToolID         string     `json:"toolId"`
	Phase          string     `json:"phase"`
	Name           string     `json:"name,omitempty"`
	Kind           string     `json:"kind,omitempty"`
	Title          string     `json:"title,omitempty"`
	Target         string     `json:"target,omitempty"`
	Locations      []Location `json:"locations,omitempty"`
	InputRef       string     `json:"inputRef,omitempty"`
	ResultRef      string     `json:"resultRef,omitempty"`
	Status         string     `json:"status,omitempty"`
	Error          string     `json:"error,omitempty"`
	DurationMS     int        `json:"durationMs,omitempty"`
	Diff           string     `json:"diff,omitempty"`
	Output         string     `json:"output,omitempty"`
	MCPServer      string     `json:"mcpServer,omitempty"`
	MCPTool        string     `json:"mcpTool,omitempty"`
	ExitCode       *int       `json:"exitCode,omitempty"`
	Interrupted    bool       `json:"interrupted,omitempty"`
	Cwd            string     `json:"cwd,omitempty"`
	Ref            string     `json:"ref,omitempty"`
	InputKey       string     `json:"inputKey,omitempty"`
	SpawnsScope    string     `json:"spawnsScope,omitempty"`
	AddressesScope string     `json:"addressesScope,omitempty"`
}
