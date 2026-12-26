package provider

type preferenceBody struct {
	ID          string `json:"id"`
	Disabled    bool   `json:"disabled"`
	MCPDisabled bool   `json:"mcpDisabled"`
}
