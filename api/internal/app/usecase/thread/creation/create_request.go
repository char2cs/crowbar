package creation

type CreateRequest struct {
	ID              string
	Space           string
	Folder          string
	ParentThread    string
	Prompt          string
	PromptID        string
	Provider        string
	Model           string
	Effort          string
	PermissionLevel string
	Surface         string
	Footer          []CreateFooter
}
