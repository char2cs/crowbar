package newthread

type CreateRequest struct {
	ID           string         `json:"-"`
	Space        string         `json:"-"`
	Folder       string         `json:"folder"`
	ParentThread string         `json:"parentThreadId,omitempty"`
	Prompt       string         `json:"prompt,omitempty"`
	Provider     string         `json:"provider,omitempty"`
	Surface      string         `json:"surface"`
	Footer       []CreateFooter `json:"footer,omitempty"`
}
