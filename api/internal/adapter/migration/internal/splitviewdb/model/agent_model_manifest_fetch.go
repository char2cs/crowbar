package model

type AgentModelManifestFetch struct {
	ID      string `gorm:"primaryKey"`
	Enabled bool
}

func (AgentModelManifestFetch) TableName() string {
	return "agent_model_manifest_fetches"
}
