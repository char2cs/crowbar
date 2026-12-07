package transcript

type SubagentBody struct {
	Phase       string         `json:"phase"`
	SpawnToolID string         `json:"spawnToolId,omitempty"`
	Type        string         `json:"type,omitempty"`
	Title       string         `json:"title,omitempty"`
	Status      string         `json:"status,omitempty"`
	Result      string         `json:"result,omitempty"`
	Usage       *SubagentUsage `json:"usage,omitempty"`
}
