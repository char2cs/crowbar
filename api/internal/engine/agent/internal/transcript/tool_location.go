package transcript

type ToolLocation struct {
	Path string `json:"path"`
	Line int    `json:"line,omitempty"`
}
