package contributionview

type View struct {
	ID        string `json:"id"`
	Entry     string `json:"entry"`
	For       string `json:"for"`
	PageShare int    `json:"pageShare,omitempty"`
	Narrow    string `json:"narrow,omitempty"`
}
