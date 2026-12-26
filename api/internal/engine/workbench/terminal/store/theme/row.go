package theme

type Row struct {
	ID         string `json:"-"`
	Background string `json:"background"`
	Foreground string `json:"foreground"`
}

func (Row) TableName() string {
	return "terminal_theme"
}
