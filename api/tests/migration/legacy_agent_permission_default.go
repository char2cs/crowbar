package migration

type legacyAgentPermissionDefault struct {
	ID    string `gorm:"primaryKey"`
	Level string
}

func (legacyAgentPermissionDefault) TableName() string {
	return "agent_permission_defaults"
}
