package chrome

type SettingsEntry struct {
	Page   string          `json:"page"`
	Search string          `json:"search"`
	Rows   []SettingRow    `json:"rows"`
	Dialog *SettingsDialog `json:"dialog"`
}
