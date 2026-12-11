package document

type documentView struct {
	refView
	Content  string `json:"content"`
	Encoding string `json:"encoding,omitempty"`
}
