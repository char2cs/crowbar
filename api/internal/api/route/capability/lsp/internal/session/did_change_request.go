package session

type didChangeRequest struct {
	Path string `json:"path" binding:"required"`
	Text string `json:"text"`
}
