package view

type Document struct {
	Ref
	Content  string `json:"content"`
	Encoding string `json:"encoding,omitempty"`
	Version  string `json:"version"`
}
