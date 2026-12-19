package permission

type Default struct {
	ID    string `gorm:"primaryKey"`
	Level string
}

const DefaultLevelKey = "default"

func Levels() []string { return []string{"guarded", "trusted", "full-auto"} }

func (Default) TableName() string { return "agent_permission_defaults" }
