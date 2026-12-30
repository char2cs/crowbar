package shape

type Pull struct {
	Issue
	Draft    bool    `json:"draft"`
	MergedAt *string `json:"merged_at"`
	Head     Ref     `json:"head"`
	Base     Ref     `json:"base"`
}
