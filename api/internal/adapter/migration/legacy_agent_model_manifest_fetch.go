package migration

type legacyAgentModelManifestFetch struct {
	ID      string `gorm:"primaryKey"`
	Enabled bool
}

func (legacyAgentModelManifestFetch) TableName() string {
	return "agent_model_manifest_fetches"
}
