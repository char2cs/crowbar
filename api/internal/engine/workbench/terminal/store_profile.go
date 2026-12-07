package terminal

type StoreProfile struct {
	ID               string        `json:"id"`
	Name             string        `json:"name"`
	Shell            string        `json:"shell,omitempty"`
	StartupDirectory string        `json:"startupDirectory,omitempty"`
	StartupCommands  StoreCommands `json:"startupCommands"`
	Icon             string        `json:"icon,omitempty"`
	Color            string        `json:"color,omitempty"`
}

func (StoreProfile) TableName() string {
	return "terminal_profiles"
}
