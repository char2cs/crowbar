package chrome

type SettingsDialog struct {
	Title string       `json:"title"`
	Rows  []SettingRow `json:"rows"`
}
