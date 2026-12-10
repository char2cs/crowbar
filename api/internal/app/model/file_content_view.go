package model

import "github.com/char2cs/crowbar/api/internal/domain"

type FileContentView struct {
	Content  string `json:"content"`
	Encoding string `json:"encoding,omitempty"`
}

func FileContentViewOf(
	source domain.FileContent,
) FileContentView {
	return FileContentView{
		Content:  source.Content,
		Encoding: source.Encoding,
	}
}
