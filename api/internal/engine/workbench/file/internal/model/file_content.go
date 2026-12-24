package model

type FileContent struct {
	Content  string `json:"content"`
	Encoding string `json:"encoding,omitempty"`
}
