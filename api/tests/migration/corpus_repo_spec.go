package migration

type corpusRepoSpec struct {
	Project    legacyProject
	Name       string
	Path       string
	NodeParent string
	Label      string
	Color      string
	Emoji      string
	HasIcon    bool
	Deleting   bool
}
