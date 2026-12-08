package thread

type CreateSpec struct {
	ID           string
	SpaceID      string
	Folder       string
	ParentThread string
	Prompt       string
	ProviderID   string
	Surface      string
	Cwd          string
}
