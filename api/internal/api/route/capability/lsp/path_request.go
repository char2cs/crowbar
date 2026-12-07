package lsp

type pathRequest struct {
	Path string `json:"path" binding:"required"`
}
