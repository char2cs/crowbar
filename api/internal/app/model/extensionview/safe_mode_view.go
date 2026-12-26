package extensionview

type SafeModeView struct {
	Active bool     `json:"active"`
	Blamed []string `json:"blamed"`
}
