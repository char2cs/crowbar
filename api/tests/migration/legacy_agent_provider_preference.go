package migration

type legacyAgentProviderPreference struct {
	ProviderID  string `gorm:"primaryKey" json:"providerId"`
	Priority    int    `json:"priority"`
	Disabled    bool   `json:"disabled"`
	MCPDisabled bool   `json:"mcpDisabled"`
}

func (legacyAgentProviderPreference) TableName() string {
	return "agent_provider_preferences"
}
