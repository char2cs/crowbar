package structure

type semanticTokensRequest struct {
	Path             string `json:"path" binding:"required"`
	PreviousResultID string `json:"previousResultId"`
}
