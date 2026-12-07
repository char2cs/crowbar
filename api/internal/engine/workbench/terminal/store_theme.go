package terminal

type StoreTheme struct {
	ID         string `json:"-"`
	Background string `json:"background"`
	Foreground string `json:"foreground"`
}

func (StoreTheme) TableName() string {
	return "terminal_theme"
}
