package model

type AgentPermissionDefault struct {
	ID    string `gorm:"primaryKey"`
	Level string
}

func (AgentPermissionDefault) TableName() string {
	return "agent_permission_defaults"
}
