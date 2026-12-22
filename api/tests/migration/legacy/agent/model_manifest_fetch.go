package agent

type ModelManifestFetch struct {
	ID      string `gorm:"primaryKey"`
	Enabled bool
}

func (ModelManifestFetch) TableName() string {
	return "agent_model_manifest_fetches"
}
