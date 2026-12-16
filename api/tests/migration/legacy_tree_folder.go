package migration

type legacyTreeFolder struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	RepositoryID string `json:"repoId,omitempty"`
	HomeID       string `json:"homeId,omitempty"`
}
