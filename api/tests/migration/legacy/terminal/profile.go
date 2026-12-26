package terminal

type Profile struct {
	ID               string   `gorm:"primaryKey" json:"id"`
	Name             string   `json:"name"`
	Shell            string   `json:"shell,omitempty"`
	StartupDirectory string   `json:"startupDirectory,omitempty"`
	StartupCommands  []string `gorm:"serializer:json" json:"startupCommands"`
	Icon             string   `json:"icon,omitempty"`
	Color            string   `json:"color,omitempty"`
}

func (Profile) TableName() string {
	return "terminal_profiles"
}
