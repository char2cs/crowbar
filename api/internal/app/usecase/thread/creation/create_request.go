package creation

type CreateRequest struct {
	ID           string
	Space        string
	Folder       string
	ParentThread string
	Prompt       string
	Provider     string
	Surface      string
	Footer       []CreateFooter
}
