package storm

type Tool struct {
	Name   string         `json:"name"`
	Schema map[string]any `json:"inputSchema"`
}
