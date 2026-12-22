package agent

type PermissionDefault struct {
	ID    string `gorm:"primaryKey"`
	Level string
}

func (PermissionDefault) TableName() string {
	return "agent_permission_defaults"
}
