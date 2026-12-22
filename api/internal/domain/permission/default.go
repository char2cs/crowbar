package permission

type PermissionDefault struct {
	ID    string `gorm:"primaryKey"`
	Level string
}

const PermissionDefaultLevelKey = "default"

func PermissionLevels() []string { return []string{"guarded", "trusted", "full-auto"} }

func (PermissionDefault) TableName() string { return "agent_permission_defaults" }
