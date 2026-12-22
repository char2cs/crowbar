package tool

type Location struct {
	Path string `json:"path"`
	Line int    `json:"line,omitempty"`
}
