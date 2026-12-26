package model

type FileContent struct {
	Content  string `json:"content"`
	Encoding string `json:"encoding,omitempty"`
	Version  string `json:"version,omitempty"`
}
