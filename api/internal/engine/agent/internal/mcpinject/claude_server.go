package mcpinject

type claudeServer struct {
	Type       string            `json:"type"`
	URL        string            `json:"url"`
	Headers    map[string]string `json:"headers"`
	AlwaysLoad bool              `json:"alwaysLoad,omitempty"`
	Timeout    int               `json:"timeout,omitempty"`
}
